package commands

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"nyxbot-go/internal/httpx"
	"nyxbot-go/internal/logger"
)

// Cliente PussyBox (https://pussybox.moe/docs): cria um "job" com o link do
// post e devolve os arquivos (vídeo, foto, áudio/música) já baixados pelo
// servidor deles. Grátis, sem chave. Suporta TikTok, Instagram, YouTube, X,
// Threads, Kwai, Pinterest, Spotify e SoundCloud — inclusive link curto.
//
// Fluxo: POST /api/v1/jobs {url, quality} -> polling de GET /api/v1/jobs/{id}
// usando cada "part" assim que fica pronta (o áudio chega antes do vídeo
// terminar e muito antes da transcrição); com o job done, GET
// /api/v1/posts/{id} traz media[]/audio/music.tracks[] com downloadUrl.
// (Nada de wait:"media": ele segura a resposta até a mídia inteira ficar
// pronta — pra .play só o áudio interessa, e polling entrega na hora.)
//
// Limites do serviço (por IP): 60 jobs/10min, 6 a cada 30s por rede. Por isso
// aqui não há retry agressivo: em 429 a gente só repassa o erro, e quem chama
// cai para o caminho antigo (RapidAPI/Cobalt/yt-dlp).
const (
	pussyboxDefaultBase   = "https://pussybox.moe"
	pussyboxMaxVideoBytes = 30 << 20
	pussyboxMaxAudioBytes = 25 << 20

	pussyboxWantVideo = "video"
	pussyboxWantAudio = "audio"
	pussyboxWantAny   = "any"
)

// errPussyBoxTooLarge marca arquivo que passou do limite do WhatsApp: é erro
// definitivo (a mesma mídia viria pelo polling), então o download para aí e
// quem chamou cai pro fallback antigo na hora, sem esperar timeout.
var errPussyBoxTooLarge = errors.New("arquivo grande demais para o WhatsApp")

// pussyboxBaseURL lê PUSSYBOX_API_URL (padrão https://pussybox.moe).
func pussyboxBaseURL() string {
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("PUSSYBOX_API_URL")), "/")
	if base == "" {
		return pussyboxDefaultBase
	}
	if !strings.HasPrefix(base, "http://") && !strings.HasPrefix(base, "https://") {
		base = "https://" + base
	}
	return base
}

// pussyboxEnabled permite desligar tudo com PUSSYBOX_ENABLE=0 (ou =false/off).
func pussyboxEnabled() bool {
	if v := strings.ToLower(strings.TrimSpace(os.Getenv("PUSSYBOX_DISABLED"))); v == "1" || v == "true" {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(os.Getenv("PUSSYBOX_ENABLE"))) {
	case "0", "false", "off", "disabled":
		return false
	}
	return true
}

// pussyboxQuality lê PUSSYBOX_QUALITY (min|medium|ultra, padrão medium/720p —
// tamanho bom pro WhatsApp sem perder tempo no download).
func pussyboxQuality() string {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("PUSSYBOX_QUALITY"))) {
	case "min", "ultra":
		return strings.ToLower(strings.TrimSpace(os.Getenv("PUSSYBOX_QUALITY")))
	default:
		return "medium"
	}
}

// pussyboxSupportedURL diz se o host é uma das plataformas que o PussyBox abre.
// Facebook/Reddit/Vimeo etc. ficam de fora de propósito: a API deles não lista
// essas redes, então nem vale gastar job — o fallback antigo assume.
func pussyboxSupportedURL(rawURL string) bool {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	host := strings.ToLower(u.Hostname())
	if host == "" {
		return false
	}
	// Pinterest tem domínio localizado (pinterest.com.br, .co.uk...) e o curto pin.it.
	if host == "pin.it" || strings.HasSuffix(host, ".pin.it") {
		return true
	}
	for _, label := range strings.Split(host, ".") {
		if label == "pinterest" {
			return true
		}
	}
	for _, d := range []string{
		"tiktok.com", "instagram.com", "x.com", "twitter.com",
		"threads.com", "threads.net", "kwai.com",
		"youtube.com", "youtu.be", "spotify.com", "spotify.link",
		"soundcloud.com",
	} {
		if host == d || strings.HasSuffix(host, "."+d) {
			return true
		}
	}
	return false
}

// pussyboxMedia é o arquivo já baixado em memória, com o tipo pra o chamador
// decidir SendVideo/SendImage/SendAudio.
type pussyboxMedia struct {
	Data        []byte
	Kind        string // "video", "image" ou "audio"
	ContentType string
	Name        string
	Title       string
	TrackCount  int // faixas em álbum/playlist do Spotify/SoundCloud (0 = não se aplica)
}

type pussyboxFileRef struct {
	Type        string `json:"type"`
	Role        string `json:"role"`
	Name        string `json:"name"`
	ContentType string `json:"contentType"`
	Size        int64  `json:"size"`
	URL         string `json:"url"`
	DownloadURL string `json:"downloadUrl"`
}

type pussyboxMusicTrack struct {
	Title string           `json:"title"`
	Audio *pussyboxFileRef `json:"audio"`
}

type pussyboxMusic struct {
	Kind   string               `json:"kind"`
	Tracks []pussyboxMusicTrack `json:"tracks"`
}

// pussyboxPostData serve tanto pro resumo que vem no fim do job quanto pro
// detalhe completo de GET /api/v1/posts/{id} (aí media/audio/music vêm cheios).
type pussyboxPostData struct {
	ID       string            `json:"id"`
	Platform string            `json:"platform"`
	Type     string            `json:"type"`
	Title    string            `json:"title"`
	Caption  string            `json:"caption"`
	Page     string            `json:"page"`
	API      string            `json:"api"`
	Media    []pussyboxFileRef `json:"media"`
	Audio    *pussyboxFileRef  `json:"audio"`
	Music    *pussyboxMusic    `json:"music"`
}

// UnmarshalJSON tolerante: o resumo do post que vem no job traz "media" como
// CONTAGEM (número) e "audio" como BOOL — ex.: {"media":1,"audio":true,
// "api":"https://pussybox.moe/api/v1/posts/abc"} — enquanto o detalhe (GET
// /api/v1/posts/{id}) traz media[] e audio{...}. Aceitar os dois formatos é
// obrigatório: sem isso o decode falha (HTTP 200!) e o download já feito pelo
// PussyBox é jogado fora.
func (p *pussyboxPostData) UnmarshalJSON(data []byte) error {
	type Alias pussyboxPostData
	aux := &struct {
		Media json.RawMessage `json:"media"`
		Audio json.RawMessage `json:"audio"`
		*Alias
	}{Alias: (*Alias)(p)}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	p.Media = nil
	p.Audio = nil
	if len(aux.Media) > 0 && aux.Media[0] == '[' {
		if err := json.Unmarshal(aux.Media, &p.Media); err != nil {
			return err
		}
	}
	if len(aux.Audio) > 0 && aux.Audio[0] == '{' {
		var audio pussyboxFileRef
		if err := json.Unmarshal(aux.Audio, &audio); err != nil {
			return err
		}
		p.Audio = &audio
	}
	return nil
}

type pussyboxJobRef struct {
	ID    string `json:"id"`
	State string `json:"state"`
}

type pussyboxPart struct {
	State string            `json:"state"`
	Files []pussyboxFileRef `json:"files"`
}

type pussyboxJobResponse struct {
	Success bool                      `json:"success"`
	Status  string                    `json:"status"`
	Message string                    `json:"message"`
	Solution string                   `json:"solution"`
	Job     *pussyboxJobRef           `json:"job"`
	Post    *pussyboxPostData         `json:"post"`
	Parts   map[string]pussyboxPart   `json:"parts"`
}

type pussyboxPostResponse struct {
	Success  bool             `json:"success"`
	Status   string           `json:"status"`
	Message  string           `json:"message"`
	Solution string           `json:"solution"`
	Post     pussyboxPostData `json:"post"`
}

func pussyboxErr(status, message, solution string) error {
	status = strings.TrimSpace(status)
	message = strings.TrimSpace(message)
	if message == "" {
		message = "sem detalhes do PussyBox"
	}
	if status != "" {
		return fmt.Errorf("PussyBox (%s): %s", status, message)
	}
	if solution != "" {
		return fmt.Errorf("%s (%s)", message, solution)
	}
	return fmt.Errorf("PussyBox: %s", message)
}

type pussyboxClient struct {
	base         string
	http         *http.Client
	quality      string
	pollInterval time.Duration
	timeout      time.Duration
}

func newPussyBoxClient() *pussyboxClient {
	return &pussyboxClient{
		base:         pussyboxBaseURL(),
		http:         httpx.Client(2 * time.Minute),
		quality:      pussyboxQuality(),
		pollInterval: 1200 * time.Millisecond,
		timeout:      2 * time.Minute,
	}
}

// do faz a requisição e devolve o corpo + status HTTP. Status >= 400 não é
// erro aqui: o corpo costuma trazer o erro estruturado da API (success:false).
func (c *pussyboxClient) do(method, rawURL string, body any) ([]byte, int, error) {
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, 0, err
		}
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, rawURL, rdr)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 10<<20))
	return data, resp.StatusCode, err
}

func (c *pussyboxClient) resolve(u string) string {
	u = strings.TrimSpace(u)
	if strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://") {
		return u
	}
	if strings.HasPrefix(u, "/") {
		return c.base + u
	}
	return ""
}

func pussyboxKindFor(f *pussyboxFileRef) string {
	switch strings.ToLower(strings.TrimSpace(f.Type)) {
	case "video":
		return "video"
	case "image", "photo":
		return "image"
	case "audio":
		return "audio"
	}
	ct := strings.ToLower(f.ContentType)
	switch {
	case strings.HasPrefix(ct, "video/"):
		return "video"
	case strings.HasPrefix(ct, "audio/"):
		return "audio"
	case strings.HasPrefix(ct, "image/"):
		return "image"
	}
	ext := strings.ToLower(filepath.Ext(f.Name))
	switch ext {
	case ".mp4", ".webm", ".mov", ".mkv":
		return "video"
	case ".mp3", ".m4a", ".ogg", ".opus", ".wav":
		return "audio"
	case ".jpg", ".jpeg", ".png", ".webp", ".gif":
		return "image"
	}
	// M4A pode vir sem contentType nenhum (ex.: faixas de álbum do Spotify).
	return "audio"
}

// pickFromPost escolhe o arquivo conforme a intenção. Devolve também quantas
// faixas tem um álbum/playlist, pra o comando avisar que só mandou a primeira.
func pickFromPost(post *pussyboxPostData, want string) (*pussyboxFileRef, string, int) {
	tracks := 0
	var firstTrack *pussyboxFileRef
	if post.Music != nil && len(post.Music.Tracks) > 0 {
		tracks = len(post.Music.Tracks)
		firstTrack = post.Music.Tracks[0].Audio
	}
	if want == pussyboxWantAudio {
		if post.Audio != nil {
			return post.Audio, "audio", tracks
		}
		if firstTrack != nil {
			return firstTrack, "audio", tracks
		}
		return nil, "", tracks
	}
	for i := range post.Media {
		if pussyboxKindFor(&post.Media[i]) == "video" {
			return &post.Media[i], "video", tracks
		}
	}
	for i := range post.Media {
		if pussyboxKindFor(&post.Media[i]) == "image" {
			return &post.Media[i], "image", tracks
		}
	}
	if post.Audio != nil {
		return post.Audio, "audio", tracks
	}
	if firstTrack != nil {
		return firstTrack, "audio", tracks
	}
	return nil, "", tracks
}

// pickFromParts usa as entregas adiantadas do job (parts.video/audio/images)
// para não esperar a transcrição/comentários ficarem prontos.
func pickFromParts(parts map[string]pussyboxPart, want string) (*pussyboxFileRef, string) {
	var order []string
	switch want {
	case pussyboxWantAudio:
		order = []string{"audio"}
	case pussyboxWantVideo:
		order = []string{"video", "images", "audio"}
	default:
		order = []string{"video", "images", "audio"}
	}
	for _, name := range order {
		part, ok := parts[name]
		if !ok || !strings.EqualFold(part.State, "ready") || len(part.Files) == 0 {
			continue
		}
		f := part.Files[0]
		return &f, pussyboxKindFor(&f)
	}
	return nil, ""
}

func (c *pussyboxClient) fetchPost(ref *pussyboxPostData) (*pussyboxPostData, error) {
	u := c.resolve(ref.API)
	if u == "" {
		if strings.TrimSpace(ref.ID) == "" {
			return nil, fmt.Errorf("PussyBox: post sem id/api")
		}
		u = c.base + "/api/v1/posts/" + url.PathEscape(ref.ID)
	}
	data, status, err := c.do(http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	var res pussyboxPostResponse
	if err := json.Unmarshal(data, &res); err != nil {
		return nil, fmt.Errorf("PussyBox: resposta inválida do post (HTTP %d)", status)
	}
	if !res.Success {
		return nil, pussyboxErr(res.Status, res.Message, res.Solution)
	}
	return &res.Post, nil
}

// downloadFileBytes baixa com o limite real de mídia (o c.do é pensado pra JSON
// e trunca em 10MB; vídeo de 25MB não pode passar por ele).
func (c *pussyboxClient) downloadFileBytes(f *pussyboxFileRef, maxBytes int64) ([]byte, error) {
	u := c.resolve(f.DownloadURL)
	if u == "" {
		u = c.resolve(f.URL)
	}
	if u == "" {
		return nil, fmt.Errorf("PussyBox: arquivo sem link de download")
	}
	if maxBytes <= 0 {
		maxBytes = pussyboxMaxVideoBytes
	}
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("PussyBox: download do arquivo falhou (HTTP %d)", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("%w (passa de %dMB)", errPussyBoxTooLarge, maxBytes>>20)
	}
	if len(data) < 512 {
		return nil, fmt.Errorf("PussyBox: arquivo baixado inválido")
	}
	return data, nil
}

func (c *pussyboxClient) mediaFromPost(post *pussyboxPostData, want string, maxBytes int64) (pussyboxMedia, bool, error) {
	ref, kind, tracks := pickFromPost(post, want)
	if ref == nil {
		return pussyboxMedia{}, false, nil
	}
	data, err := c.downloadFileBytes(ref, maxBytes)
	if err != nil {
		return pussyboxMedia{}, true, err
	}
	title := strings.TrimSpace(post.Title)
	if title == "" {
		title = strings.TrimSpace(post.Caption)
	}
	return pussyboxMedia{
		Data:        data,
		Kind:        kind,
		ContentType: ref.ContentType,
		Name:        ref.Name,
		Title:       title,
		TrackCount:  tracks,
	}, true, nil
}

func (c *pussyboxClient) cancelJob(jobID string) {
	_, _, _ = c.do(http.MethodPost, c.base+"/api/v1/jobs/"+url.PathEscape(jobID)+"/cancel", nil)
}

// download roda o fluxo completo: cria o job esperando só a mídia, lê o post
// (ou faz polling das parts) e baixa o arquivo escolhido em memória.
func (c *pussyboxClient) download(rawURL, want string, maxBytes int64) (pussyboxMedia, error) {
	data, status, err := c.do(http.MethodPost, c.base+"/api/v1/jobs", map[string]any{
		"url":     rawURL,
		"quality": c.quality,
	})
	if err != nil {
		return pussyboxMedia{}, fmt.Errorf("PussyBox: %w", err)
	}
	var res pussyboxJobResponse
	if err := json.Unmarshal(data, &res); err != nil {
		snippet := string(data)
		if len(snippet) > 300 {
			snippet = snippet[:300]
		}
		logger.Yellow("[PussyBox] criação do job não decodificou (HTTP %d): %s", status, snippet)
		return pussyboxMedia{}, fmt.Errorf("PussyBox: resposta inválida ao criar o job (HTTP %d)", status)
	}
	if !res.Success {
		return pussyboxMedia{}, pussyboxErr(res.Status, res.Message, res.Solution)
	}

	// Se a resposta já trouxer o post utilizável (media/audio inline), usa;
	// senão busca o detalhe completo. Sem mídia aqui, o polling abaixo pega
	// as parts assim que ficam prontas.
	if res.Post != nil {
		if media, found, err := c.mediaFromPost(res.Post, want, maxBytes); err == nil && found {
			return media, nil
		} else if err != nil {
			if errors.Is(err, errPussyBoxTooLarge) {
				return pussyboxMedia{}, err
			}
			logger.Yellow("[PussyBox] mídia do post inline falhou: %v", err)
		}
		if detail, err := c.fetchPost(res.Post); err == nil {
			if media, found, err := c.mediaFromPost(detail, want, maxBytes); err == nil && found {
				return media, nil
			} else if err != nil {
				if errors.Is(err, errPussyBoxTooLarge) {
					return pussyboxMedia{}, err
				}
				logger.Yellow("[PussyBox] download do post falhou: %v", err)
			}
		} else {
			logger.Yellow("[PussyBox] detalhe do post falhou: %v", err)
		}
		// Sem mídia no detalhe ainda: segue pro polling pelas parts.
	}
	if res.Job == nil || strings.TrimSpace(res.Job.ID) == "" {
		return pussyboxMedia{}, fmt.Errorf("PussyBox: nenhum arquivo encontrado nesse link")
	}
	if strings.EqualFold(res.Job.State, "failed") {
		return pussyboxMedia{}, pussyboxErr(res.Status, res.Message, res.Solution)
	}

	jobID := res.Job.ID
	deadline := time.Now().Add(c.timeout)
	for {
		if time.Now().After(deadline) {
			c.cancelJob(jobID)
			return pussyboxMedia{}, fmt.Errorf("tempo esgotado esperando o PussyBox baixar o link")
		}
		time.Sleep(c.pollInterval)
		data, status, err := c.do(http.MethodGet, c.base+"/api/v1/jobs/"+url.PathEscape(jobID), nil)
		if err != nil {
			continue
		}
		var cur pussyboxJobResponse
		if err := json.Unmarshal(data, &cur); err != nil {
			continue
		}
		if !cur.Success {
			return pussyboxMedia{}, pussyboxErr(cur.Status, cur.Message, cur.Solution)
		}
		// Parte pronta = baixa já, sem esperar transcrição/comentários.
		if ref, kind := pickFromParts(cur.Parts, want); ref != nil {
			bytesData, err := c.downloadFileBytes(ref, maxBytes)
			if err == nil {
				return pussyboxMedia{Data: bytesData, Kind: kind, ContentType: ref.ContentType, Name: ref.Name}, nil
			}
			if errors.Is(err, errPussyBoxTooLarge) {
				return pussyboxMedia{}, err
			}
			logger.Yellow("[PussyBox] download da part %s falhou: %v", kind, err)
		}
		state := ""
		if cur.Job != nil {
			state = strings.ToLower(cur.Job.State)
		}
		switch state {
		case "done":
			if cur.Post != nil {
				if detail, err := c.fetchPost(cur.Post); err == nil {
					if media, found, err := c.mediaFromPost(detail, want, maxBytes); err == nil && found {
						return media, nil
					} else if errors.Is(err, errPussyBoxTooLarge) {
						return pussyboxMedia{}, err
					}
				}
				if media, found, err := c.mediaFromPost(cur.Post, want, maxBytes); err == nil && found {
					return media, nil
				} else if errors.Is(err, errPussyBoxTooLarge) {
					return pussyboxMedia{}, err
				}
			}
			return pussyboxMedia{}, fmt.Errorf("PussyBox: job pronto, mas nenhum arquivo utilizável nesse link")
		case "failed":
			return pussyboxMedia{}, pussyboxErr(cur.Status, cur.Message, cur.Solution)
		}
		_ = status
	}
}

// downloadPussyBoxMedia é o ponto de entrada dos comandos: respeita
// PUSSYBOX_ENABLE/PUSSYBOX_API_URL e só roda para links suportados.
func downloadPussyBoxMedia(rawURL, want string, maxBytes int64) (pussyboxMedia, error) {
	if !pussyboxEnabled() {
		return pussyboxMedia{}, fmt.Errorf("PussyBox desativado (PUSSYBOX_ENABLE=0)")
	}
	if !pussyboxSupportedURL(rawURL) {
		return pussyboxMedia{}, fmt.Errorf("link não suportado pelo PussyBox")
	}
	if want == pussyboxWantAudio && maxBytes <= 0 {
		maxBytes = pussyboxMaxAudioBytes
	}
	return newPussyBoxClient().download(strings.TrimSpace(rawURL), want, maxBytes)
}

// pussyboxExt infere a extensão de entrada pro ffmpeg a partir do nome/tipo.
func pussyboxExt(m pussyboxMedia) string {
	if ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(m.Name)), "."); ext != "" && len(ext) <= 5 {
		return ext
	}
	switch strings.ToLower(m.ContentType) {
	case "audio/mp4":
		return "m4a"
	case "audio/mpeg":
		return "mp3"
	case "audio/ogg":
		return "ogg"
	case "audio/webm":
		return "webm"
	case "video/webm":
		return "webm"
	default:
		if m.Kind == "video" {
			return "mp4"
		}
		return "m4a"
	}
}

func pussyboxIsMP3(m pussyboxMedia) bool {
	return strings.EqualFold(m.ContentType, "audio/mpeg") ||
		strings.HasSuffix(strings.ToLower(m.Name), ".mp3")
}

// pussyboxAudioToMP3 converte M4A/OGG pra MP3 quando preciso (o SendAudio do
// bot rotula tudo como audio/mpeg). Sem ffmpeg ou com falha, devolve o áudio
// original — o WhatsApp costuma tocar mesmo assim.
func pussyboxAudioToMP3(rootDir string, m pussyboxMedia) []byte {
	if m.Kind != "audio" || pussyboxIsMP3(m) || len(m.Data) == 0 {
		return m.Data
	}
	dir := filepath.Join(rootDir, "temp")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return m.Data
	}
	id := fmt.Sprintf("%d", time.Now().UnixNano())
	inPath := filepath.Join(dir, "pb_"+id+"."+pussyboxExt(m))
	outPath := filepath.Join(dir, "pb_"+id+".mp3")
	defer os.Remove(inPath)
	defer os.Remove(outPath)
	if err := os.WriteFile(inPath, m.Data, 0644); err != nil {
		return m.Data
	}
	ffCtx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	if err := exec.CommandContext(ffCtx, "ffmpeg", "-y", "-i", inPath, "-vn", "-ab", "192k", outPath).Run(); err != nil {
		logger.Yellow("[PussyBox] ffmpeg falhou ao converter áudio: %v", err)
		return m.Data
	}
	out, err := os.ReadFile(outPath)
	if err != nil || len(out) == 0 {
		return m.Data
	}
	return out
}

// pussyboxMediaAsMP3 converte áudio/vídeo baixado para MP3 usando o runFFmpeg
// dos comandos (ctx). Áudio que já é MP3 volta como está.
func pussyboxMediaAsMP3(ctx *Context, m pussyboxMedia) ([]byte, error) {
	if m.Kind == "audio" && pussyboxIsMP3(m) {
		return m.Data, nil
	}
	return runFFmpeg(ctx, m.Data, pussyboxExt(m), "mp3", []string{"-vn", "-ab", "192k"})
}

func pussyboxCaption(m pussyboxMedia, fallback string) string {
	title := strings.TrimSpace(m.Title)
	if title == "" {
		return fallback
	}
	if r := []rune(title); len(r) > 120 {
		title = string(r[:120]) + "..."
	}
	return title
}

func registerPussyBox(r *Registry) {
	// .spotify/.soundcloud: baixa a música (primeira faixa em álbum/playlist).
	audioOnly := func(name string, aliases []string, desc string) {
		r.Register(&Command{
			Name: name, Aliases: aliases, Category: "downloads", Description: desc,
			Execute: func(ctx *Context) error {
				targetURL := httpURLRE.FindString(ctx.Q)
				if targetURL == "" {
					return ctx.Reply("❗ Informe o link. Ex: `." + name + " <link>`")
				}
				ctx.React("🎵")
				media, err := downloadPussyBoxMedia(targetURL, pussyboxWantAudio, pussyboxMaxAudioBytes)
				if err != nil || media.Kind != "audio" {
					if err == nil {
						err = fmt.Errorf("nenhum áudio nesse link")
					}
					return ctx.Reply("❌ Erro ao baixar: " + err.Error())
				}
				data, err := pussyboxMediaAsMP3(ctx, media)
				if err != nil {
					return ctx.Reply("❌ Erro ao converter para MP3: " + err.Error())
				}
				if err := ctx.SendAudio(data, false); err != nil {
					return err
				}
				if media.TrackCount > 1 {
					logErr("Reply", ctx.Reply(fmt.Sprintf("💿 Esse link tem *%d faixas* — enviei a primeira. Pro álbum inteiro, baixa o ZIP no site: https://pussybox.moe/", media.TrackCount)))
				}
				return nil
			},
		})
	}
	audioOnly("spotify", []string{"sp"}, "Baixa música do Spotify pelo link (MP3)")
	audioOnly("soundcloud", []string{"sc"}, "Baixa música do SoundCloud pelo link (MP3)")

	// .pussybox: genérico — vídeo, foto ou música de qualquer link suportado.
	r.Register(&Command{
		Name: "pussybox", Aliases: []string{"pbdl"}, Category: "downloads",
		Description: "Baixa vídeo/foto/música de qualquer link via PussyBox (TikTok, Instagram, YouTube, X, Pinterest, Spotify...)",
		Execute: func(ctx *Context) error {
			targetURL := httpURLRE.FindString(ctx.Q)
			if targetURL == "" {
				return ctx.Reply("❗ Informe um link. Ex: `.pussybox https://www.pinterest.com/pin/123/` ou `.pussybox <link> mp3`")
			}
			wantsMP3 := asksForAudio(ctx.Body + " " + ctx.Q)
			if wantsMP3 {
				ctx.React("🎵")
			} else {
				ctx.React("📥")
			}
			media, err := downloadPussyBoxMedia(targetURL, pussyboxWantAny, pussyboxMaxVideoBytes)
			if err != nil {
				// Sem retry no PussyBox (429): cai pro caminho antigo se for vídeo.
				if !wantsMP3 {
					if data, ferr := downloadVideoFromURLMode(ctx, targetURL, false); ferr == nil && len(data) > 1024 {
						return ctx.SendVideo(data, "✅ Download concluído!", false)
					}
				}
				return ctx.Reply("❌ Erro ao baixar: " + err.Error())
			}
			if wantsMP3 && media.Kind != "image" {
				mp3, err := pussyboxMediaAsMP3(ctx, media)
				if err != nil {
					return ctx.Reply("❌ Erro ao converter para MP3: " + err.Error())
				}
				return ctx.SendAudio(mp3, false)
			}
			switch media.Kind {
			case "image":
				return ctx.SendImage(media.Data, pussyboxCaption(media, "✅ Download concluído!"))
			case "audio":
				data, err := pussyboxMediaAsMP3(ctx, media)
				if err != nil {
					return ctx.Reply("❌ Erro ao converter para MP3: " + err.Error())
				}
				return ctx.SendAudio(data, false)
			default:
				return ctx.SendVideo(media.Data, pussyboxCaption(media, "✅ Download concluído!"), false)
			}
		},
	})
}
