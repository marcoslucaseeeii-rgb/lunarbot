package commands

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"nyxbot-go/internal/httpx"
	"nyxbot-go/internal/logger"
)

type ytMeta struct {
	Title       string
	Author      string
	Published   string
	Duration    string
	Views       string
	Description string
	ThumbURL    string
}

// playGreeting is the time-of-day header of the .play info card.
func playGreeting(now time.Time) string {
	switch h := now.Hour(); {
	case h >= 5 && h < 12:
		return "𝐁𝐎𝐌 𝐃𝐈𝐀"
	case h >= 12 && h < 18:
		return "𝐁𝐎𝐀 𝐓𝐀𝐑𝐃𝐄"
	default:
		return "𝐁𝐎𝐀 𝐍𝐎𝐈𝐓𝐄"
	}
}

// humanAge turns a YouTube publish date (YYYY-MM-DD...) into the short pt-BR
// relative form the .play card shows, e.g. "há 1 ano".
func humanAge(published string, now time.Time) string {
	if len(published) < 10 {
		return ""
	}
	d, err := time.Parse("2006-01-02", published[:10])
	if err != nil {
		return ""
	}
	days := int(now.Sub(d).Hours() / 24)
	switch {
	case days <= 0:
		return "hoje"
	case days == 1:
		return "há 1 dia"
	case days < 7:
		return fmt.Sprintf("há %d dias", days)
	case days < 30:
		if w := days / 7; w == 1 {
			return "há 1 semana"
		} else {
			return fmt.Sprintf("há %d semanas", w)
		}
	case days < 365:
		if m := days / 30; m == 1 {
			return "há 1 mês"
		} else {
			return fmt.Sprintf("há %d meses", m)
		}
	default:
		if y := days / 365; y == 1 {
			return "há 1 ano"
		} else {
			return fmt.Sprintf("há %d anos", y)
		}
	}
}

// playInfoCard renders the .play info block: greeting header, requester line,
// then one row per metadata field.
func playInfoCard(greeting, requester string, meta ytMeta) string {
	var b strings.Builder
	fmt.Fprintf(&b, "⸺͟͞ꪶ⤷ ゛%sˎˊ˗\n", greeting)
	if requester != "" {
		fmt.Fprintf(&b, "↳ 『 @%s 』 - ♪\n", requester)
	}
	b.WriteString("\n⸺͟͞ꪶ𝚒𝚗𝚏𝚘𝚛𝚖𝚊çõ𝚎𝚜᭄ 🎁 ↴\n\n")
	if meta.Title != "" {
		fmt.Fprintf(&b, "⋮ ⌗ ┆🎯 Título › %s\n", meta.Title)
	}
	if meta.Published != "" {
		fmt.Fprintf(&b, "⋮ ⌗ ┆📅 Postado › %s\n", meta.Published)
	}
	if meta.Duration != "" {
		fmt.Fprintf(&b, "⋮ ⌗ ┆⏱️ Duração › %s\n", meta.Duration)
	}
	if meta.Views != "" {
		fmt.Fprintf(&b, "⋮ ⌗ ┆🧩 Views › %s visualizações\n", meta.Views)
	}
	if meta.Description != "" {
		fmt.Fprintf(&b, "⋮ ⌗ ┆📝 Descrição › %s\n", meta.Description)
	}
	return strings.TrimRight(b.String(), "\n")
}

// playNoticeDelay is how long .play waits for the audio before posting a
// "preparing" note. Cache hits come back almost instantly and don't need it;
// a real download exceeds this, so the chat gets a heads-up instead of dead air.
const playNoticeDelay = 2500 * time.Millisecond

const (
	// playQueueMax caps how many requests may wait behind the active download.
	// Beyond that the box would just pile up yt-dlp runs, so we turn people away.
	playQueueMax = 4
	// playQueueTimeout bounds how long a queued request waits for its turn.
	// A single download is capped by playFetchBudget, so this covers one full
	// run plus a little slack. Was 75s while downloads took ~120s, so queued
	// requests timed out while the active download was still running.
	playQueueTimeout = 135 * time.Second
)

var (
	// playSlot serializes .play downloads: one yt-dlp/RapidAPI run at a time
	// keeps a group spamming .play from saturating the machine.
	playSlot = make(chan struct{}, 1)
	// playWaiting counts requests queued behind the active download.
	playWaiting atomic.Int32
)

// playCacheKey identifies a .play result. The video id is the stable key; the
// raw query is only used when the search failed to resolve one.
func playCacheKey(vid, query string) string {
	if vid != "" {
		return "v:" + vid
	}
	return "q:" + query
}

// waitPlaySlot blocks until the download slot frees up. A queued request gets a
// heads-up with its position instead of sitting in silence.
func waitPlaySlot(ctx *Context) (func(), error) {
	select {
	case playSlot <- struct{}{}:
		return func() { <-playSlot }, nil
	default:
	}

	n := playWaiting.Add(1)
	defer playWaiting.Add(-1)
	if n > playQueueMax {
		return nil, fmt.Errorf("a fila do play tá cheia, tenta de novo em um minutinho")
	}
	logErr("Reply", ctx.Reply(fmt.Sprintf("⏳ Calma, já tem um áudio baixando — você é o %dº da fila. Já já eu pego o seu.", n)))
	select {
	case playSlot <- struct{}{}:
		return func() { <-playSlot }, nil
	case <-time.After(playQueueTimeout):
		return nil, fmt.Errorf("esperei demais na fila e desisti, tenta de novo")
	}
}

// formatViews turns 232917 into 232.917 (pt-BR thousands separator).
func formatViews(n int64) string {
	s := strconv.FormatInt(n, 10)
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(c)
	}
	return b.String()
}

func fetchYouTubeMeta(videoID string) ytMeta {
	meta := ytMeta{
		ThumbURL: fmt.Sprintf("https://i.ytimg.com/vi/%s/hqdefault.jpg", videoID),
	}

	// 1. Fast oEmbed for title & author (~150ms)
	var oe struct {
		Title      string `json:"title"`
		AuthorName string `json:"author_name"`
		ThumbURL   string `json:"thumbnail_url"`
	}
	if err := httpGetJSON("https://www.youtube.com/oembed?url=https://www.youtube.com/watch?v="+url.QueryEscape(videoID)+"&format=json", &oe); err == nil {
		meta.Title = oe.Title
		meta.Author = oe.AuthorName
		if oe.ThumbURL != "" {
			meta.ThumbURL = oe.ThumbURL
		}
	}

	// 2. Fast youtubei/v1/player for duration & description
	ytBody := map[string]any{
		"videoId": videoID,
		"context": map[string]any{
			"client": map[string]any{
				"clientName":    "ANDROID",
				"clientVersion": "19.09.37",
				"hl":            "pt",
				"gl":            "BR",
			},
		},
	}
	var pr struct {
		VideoDetails struct {
			Title            string `json:"title"`
			Author           string `json:"author"`
			LengthSeconds    string `json:"lengthSeconds"`
			ViewCount        string `json:"viewCount"`
			ShortDescription string `json:"shortDescription"`
		} `json:"videoDetails"`
		Microformat struct {
			PlayerMicroformatRenderer struct {
				PublishDate string `json:"publishDate"`
			} `json:"playerMicroformatRenderer"`
		} `json:"microformat"`
	}
	if httpPostJSON("https://www.youtube.com/youtubei/v1/player", ytBody, nil, &pr) == nil {
		if meta.Title == "" {
			meta.Title = pr.VideoDetails.Title
		}
		if meta.Author == "" {
			meta.Author = pr.VideoDetails.Author
		}
		if pr.VideoDetails.ShortDescription != "" {
			// The card is one line per field, so collapse any line breaks.
			meta.Description = strings.Join(strings.Fields(pr.VideoDetails.ShortDescription), " ")
		}
		if pd := pr.Microformat.PlayerMicroformatRenderer.PublishDate; pd != "" {
			meta.Published = humanAge(pd, time.Now())
		}
		if sec, err := strconv.Atoi(pr.VideoDetails.LengthSeconds); err == nil && sec > 0 {
			meta.Duration = fmt.Sprintf("%d:%02d", sec/60, sec%60)
		}
		if n, err := strconv.ParseInt(pr.VideoDetails.ViewCount, 10, 64); err == nil && n > 0 {
			meta.Views = formatViews(n)
		}
	}

	if len([]rune(meta.Description)) > 350 {
		r := []rune(meta.Description)
		meta.Description = string(r[:350]) + "..."
	}
	// Title stays empty when YouTube does not answer. A made-up label ("Áudio
	// do YouTube") looked like a real song in the card; the caller falls back to
	// the query the user actually typed.
	return meta
}

var (
	ytURLIDRE    = regexp.MustCompile(`(?:v=|youtu\.be/|shorts/|embed/)([a-zA-Z0-9_-]{11})`)
	ytSearchIDRE = regexp.MustCompile(`"videoId":"([a-zA-Z0-9_-]{11})"`)
)

func extractOrSearchYouTubeID(query string) (string, error) {
	if m := ytURLIDRE.FindStringSubmatch(query); len(m) == 2 {
		return m[1], nil
	}
	u := "https://www.youtube.com/results?search_query=" + url.QueryEscape(query)
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, u, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36")
	req.Header.Set("Accept-Language", "pt-BR,pt;q=0.9,en;q=0.8")
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return "", err
	}
	if m := ytSearchIDRE.FindSubmatch(body); len(m) == 2 {
		return string(m[1]), nil
	}
	return "", fmt.Errorf("vídeo não encontrado")
}

func downloadRapidAPIMP3(apiKey, videoID string) ([]byte, error) {
	const host = "youtube-mp3-audio-video-downloader.p.rapidapi.com"
	endpoint := fmt.Sprintf("https://%s/download-mp3/%s", host, url.PathEscape(videoID))
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-RapidAPI-Key", apiKey)
	req.Header.Set("X-RapidAPI-Host", host)
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36")

	// A conversão MP3 acontece no servidor deles e costuma passar de 20s:
	// com 20s o erro "context deadline exceeded" aparecia no chat mesmo com
	// o caminho paralelo (PussyBox/yt-dlp) ainda trabalhando.
	cl := httpx.Client(45 * time.Second)
	resp, err := cl.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("rapidapi HTTP %d: %s", resp.StatusCode, string(b))
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 30<<20))
	if err != nil {
		return nil, err
	}
	if len(data) < 1024 {
		return nil, fmt.Errorf("arquivo de áudio inválido")
	}
	return data, nil
}

// ytDlpTimeout impede que um download travado segure um worker para sempre.
const ytDlpTimeout = 3 * time.Minute

func runYtDlpWithTimeout(bin string, args ...string) ([]byte, error) {
	cctx, cancel := context.WithTimeout(context.Background(), ytDlpTimeout)
	defer cancel()
	out, err := exec.CommandContext(cctx, bin, args...).CombinedOutput()
	if cctx.Err() != nil {
		return out, fmt.Errorf("tempo esgotado")
	}
	return out, err
}

// ytDlpFailure resume a saída do yt-dlp na última linha de erro, em vez de
// despejar o log inteiro no chat.
func ytDlpFailure(out []byte, err error) string {
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	msg := strings.TrimSpace(lines[len(lines)-1])
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.HasPrefix(lines[i], "ERROR:") {
			msg = strings.TrimSpace(lines[i])
			break
		}
	}
	if msg == "" {
		msg = err.Error()
	}
	if r := []rune(msg); len(r) > 200 {
		msg = string(r[:200]) + "..."
	}
	return msg
}

// asksForAudio diz se o pedido fala em áudio, ignorando o texto dos links.
func asksForAudio(request string) bool {
	words := strings.ToLower(httpURLRE.ReplaceAllString(request, " "))
	for _, w := range []string{"mp3", "áudio", "audio", "música", "musica"} {
		if strings.Contains(words, w) {
			return true
		}
	}
	return false
}

func findYtDlp() string {
	if p, err := exec.LookPath("yt-dlp"); err == nil {
		return p
	}
	home, _ := os.UserHomeDir()
	cand := filepath.Join(home, ".local", "bin", "yt-dlp")
	if _, err := os.Stat(cand); err == nil {
		return cand
	}
	return "yt-dlp"
}

func registerDownloads(r *Registry) {
	var (
		playCancelMu sync.Mutex
		playGen      = map[string]uint64{}
	)
	cancelPlays := func(chat string) {
		playCancelMu.Lock()
		playGen[chat]++
		playCancelMu.Unlock()
	}
	// Só o .cancelar avança a geração: um .play novo não derruba o anterior,
	// que pode ser de outra pessoa do grupo.
	currentPlayGen := func(chat string) uint64 {
		playCancelMu.Lock()
		defer playCancelMu.Unlock()
		return playGen[chat]
	}
	isPlayGenActive := func(chat string, g uint64) bool {
		playCancelMu.Lock()
		defer playCancelMu.Unlock()
		return playGen[chat] == g
	}

	r.Register(&Command{
		Name: "cancelar", Aliases: []string{"cancel", "cancelarplay", "pararplay"}, Category: "downloads",
		Description: "Cancela o download de música em andamento/fila no chat",
		Execute: func(ctx *Context) error {
			cancelPlays(ctx.From.String())
			return ctx.Reply("🛑 Download cancelado para este chat.")
		},
	})

	r.Register(&Command{
		Name: "play", Aliases: []string{"ytmp3", "musica"}, Category: "downloads",
		Description: "Baixa áudio do YouTube pelo nome ou link",
		Execute: func(ctx *Context) error {
			if ctx.Q == "" {
				return ctx.Reply("❗ Informe o nome da música ou link.")
			}
			myGen := currentPlayGen(ctx.From.String())
			ctx.React("🎵")

			// Resolve the video id fast: URL regex hit, otherwise one search page.
			// Link direto de outra rede (Spotify, TikTok, SoundCloud...) não é
			// vídeo do YouTube: buscar no YouTube trocaria o pedido por um
			// vídeo qualquer. Nesse caso o fetchPlayAudio recebe o link
			// original e o PussyBox/Cobalt fazem o download do lugar certo.
			vid := ""
			trimmedQ := strings.TrimSpace(ctx.Q)
			directForeignLink := trimmedQ == httpURLRE.FindString(ctx.Q) && trimmedQ != "" && ytURLIDRE.FindString(ctx.Q) == ""
			if !directForeignLink {
				if v, err := extractOrSearchYouTubeID(ctx.Q); err == nil && v != "" {
					vid = v
				}
			}

			cacheKey := playCacheKey(vid, ctx.Q)
			cached := playCacheGet(cacheKey)

			// Metadata and cover are fetched in parallel with the audio so the
			// info card can go out while the song is still downloading.
			type metaRes struct {
				meta  ytMeta
				thumb []byte
			}
			metaCh := make(chan metaRes, 1)
			if vid != "" {
				go func() {
					defer func() {
						if r := recover(); r != nil {
							logger.Red("[safego] panic em tarefa de download: %v", r)
							metaCh <- metaRes{}
						}
					}()
					m := fetchYouTubeMeta(vid)
					t, _ := httpGetBytes(m.ThumbURL)
					metaCh <- metaRes{m, t}
				}()
			} else {
				metaCh <- metaRes{}
			}

			type audioRes struct {
				data []byte
				err  error
			}
			audioCh := make(chan audioRes, 1)

			// Cache hits skip the download slot entirely; otherwise grab it up
			// front so the download runs while the info card is being built.
			var releaseSlot func()
			startAudio := func(release func()) {
				go func() {
					defer func() {
						if r := recover(); r != nil {
							logger.Red("[safego] panic em tarefa de download: %v", r)
							audioCh <- audioRes{err: fmt.Errorf("panic no download: %v", r)}
						}
					}()
					defer release()
					d, e := fetchPlayAudio(ctx.Config.RootDir, ctx.Config.RapidAPIKey, vid, ctx.Q)
					audioCh <- audioRes{d, e}
				}()
			}
			if len(cached) > 0 {
				audioCh <- audioRes{data: cached}
			} else {
				select {
				case playSlot <- struct{}{}:
					releaseSlot = func() { <-playSlot }
					startAudio(releaseSlot)
				default:
					// Another song is downloading: the card goes out first and
					// the queue note follows it.
				}
			}

			// Info card first, so something appears immediately.
			if mr := <-metaCh; vid != "" {
				if mr.meta.Title == "" && !strings.HasPrefix(strings.ToLower(strings.TrimSpace(ctx.Q)), "http") {
					mr.meta.Title = strings.TrimSpace(ctx.Q)
				}
				card := playInfoCard(playGreeting(time.Now()), ctx.PushName, mr.meta)
				if len(mr.thumb) > 0 {
					logErr("SendImage", ctx.SendImage(mr.thumb, card))
				} else {
					logErr("Reply", ctx.Reply(card))
				}
			}

			// Slot was busy: join the queue, with a heads-up, instead of piling
			// another download on top of the one already running.
			queued := false
			if releaseSlot == nil && len(cached) == 0 {
				release, err := waitPlaySlot(ctx)
				if err != nil {
					return ctx.Reply("❌ " + err.Error())
				}
				queued = true
				startAudio(release)
			}

			// Wait for the audio, but don't leave the chat in silence: if it
			// isn't ready quickly, post a "preparing" note right below the info
			// card, then drop the audio itself underneath that. A queued request
			// already got its note, so it skips this one.
			var res audioRes
			select {
			case res = <-audioCh:
			case <-time.After(playNoticeDelay):
				if !queued {
					logErr("Reply", ctx.Reply("🎵 *Preparando o áudio...*"))
				}
				res = <-audioCh
			}
			if !isPlayGenActive(ctx.From.String(), myGen) {
				return nil
			}
			if res.err != nil || len(res.data) == 0 {
				msg := "falha ao baixar"
				if res.err != nil {
					msg = res.err.Error()
				}
				return ctx.Reply("❌ Erro ao baixar: " + msg)
			}
			return ctx.SendAudio(res.data, false)
		},
	})

	r.Register(&Command{
		Name: "ytmp4", Aliases: []string{"video"}, Category: "downloads",
		Description: "Baixa vídeo do YouTube",
		Execute: func(ctx *Context) error {
			if ctx.Q == "" {
				return ctx.Reply("❗ Informe o nome ou link do vídeo.")
			}
			ctx.React("🎬")
			query := ctx.Q
			// Link direto do YouTube: PussyBox primeiro (rápido, sem yt-dlp).
			if u := httpURLRE.FindString(query); u != "" && pussyboxSupportedURL(u) {
				if media, err := downloadPussyBoxMedia(u, pussyboxWantVideo, pussyboxMaxVideoBytes); err == nil && media.Kind == "video" && len(media.Data) > 1024 {
					return ctx.SendVideo(media.Data, "🎬 "+pussyboxCaption(media, ctx.Q), false)
				} else if err != nil {
					logger.Yellow("[PussyBox] ytmp4: %v (usando yt-dlp)", err)
				}
			}
			if !strings.HasPrefix(query, "http") {
				query = "ytsearch1:" + query
			}
			outPath := filepath.Join(ctx.Config.RootDir, "temp", fmt.Sprintf("vid_%d.mp4", time.Now().UnixNano()))
			defer os.Remove(outPath)
			if out, err := runYtDlpWithTimeout(findYtDlp(), "-f", "mp4[filesize<30M]/best[ext=mp4]/best", "--max-filesize", "30M", "-o", outPath, query); err != nil {
				return ctx.Reply("❌ Erro ao baixar vídeo: " + ytDlpFailure(out, err))
			}
			data, err := os.ReadFile(outPath)
			if err != nil {
				// yt-dlp sai sem erro e sem arquivo quando passa do limite.
				return ctx.Reply("❌ Não consegui baixar: o vídeo passa de 30MB.")
			}
			return ctx.SendVideo(data, "🎬 "+ctx.Q, false)
		},
	})

	r.Register(&Command{
		Name: "ytsearch", Aliases: []string{"yts"}, Category: "downloads",
		Description: "Pesquisa vídeos no YouTube",
		Execute: func(ctx *Context) error {
			if ctx.Q == "" {
				return ctx.Reply("❗ Informe o que deseja pesquisar.")
			}
			out, err := runYtDlpWithTimeout(findYtDlp(), "--flat-playlist", "--print", "%(title)s | https://youtu.be/%(id)s", "ytsearch5:"+ctx.Q)
			if err != nil {
				return ctx.Reply("❌ Erro na pesquisa: " + err.Error())
			}
			return ctx.Reply("🔎 *Resultados YouTube:*\n\n" + strings.TrimSpace(string(out)))
		},
	})

	socialDownloader := func(name string, aliases []string, desc string) {
		r.Register(&Command{
			Name: name, Aliases: aliases, Category: "downloads", Description: desc,
			Execute: func(ctx *Context) error {
				targetURL := httpURLRE.FindString(ctx.Q)
				if targetURL == "" {
					return ctx.Reply("❗ Informe uma URL válida.")
				}
				wantsMP3 := asksForAudio(ctx.Body + " " + ctx.Q)
				if wantsMP3 {
					ctx.React("🎵")
				} else {
					ctx.React("📥")
				}

				var data []byte
				var isImg bool
				var err error
				// 1º PussyBox (grátis, sem chave; cobre Pinterest/Spotify/etc.).
				// Qualquer erro cai pra cadeia antiga (RapidAPI → tikwm → yt-dlp).
				if media, perr := downloadPussyBoxMedia(targetURL, pussyboxWantAny, pussyboxMaxVideoBytes); perr == nil && len(media.Data) > 512 {
					// Áudio é áudio: manda como áudio, com ou sem "mp3" no pedido.
					if media.Kind == "audio" {
						mp3, cerr := pussyboxMediaAsMP3(ctx, media)
						if cerr != nil {
							return ctx.Reply("❌ Erro ao converter para MP3: " + cerr.Error())
						}
						return ctx.SendAudio(mp3, false)
					}
					data = media.Data
					isImg = media.Kind == "image"
				} else if perr != nil {
					logger.Yellow("[PussyBox] %s: %v (usando fallback)", name, perr)
				}
				if len(data) <= 512 && ctx.Config.RapidAPIKey != "" {
					data, isImg, err = downloadRapidSocialMedia(ctx.Config.RapidAPIKey, targetURL)
				}
				if err != nil || len(data) <= 512 {
					isImg = false
					// PussyBox já foi tentado acima: não gastar outro job aqui.
					data, err = downloadVideoFromURLMode(ctx, targetURL, false)
				}
				if err != nil || len(data) == 0 {
					return ctx.Reply("❌ Erro ao baixar: " + fmt.Sprint(err))
				}
				if wantsMP3 && !isImg {
					mp3, err := runFFmpeg(ctx, data, "mp4", "mp3", []string{"-vn", "-ab", "192k"})
					if err != nil {
						return ctx.Reply("❌ Erro ao converter para MP3: " + err.Error())
					}
					return ctx.SendAudio(mp3, false)
				}
				if isImg {
					return ctx.SendImage(data, "✅ Download concluído!")
				}
				return ctx.SendVideo(data, "✅ Download concluído!", false)
			},
		})
	}
	socialDownloader("tiktok", []string{"tt"}, "Baixa vídeo/foto do TikTok sem marca d'água")
	socialDownloader("instagram", []string{"ig", "insta", "reels"}, "Baixa Reels/post/story do Instagram")
	socialDownloader("facebook", []string{"fb"}, "Baixa vídeo/Reels do Facebook")
	socialDownloader("x", []string{"twitter", "tw"}, "Baixa vídeo/GIF/foto do X (Twitter)")
	socialDownloader("kwai", []string{"kw"}, "Baixa vídeo do Kwai")
	socialDownloader("baixar", []string{"dl", "alldl", "vimeo", "reddit", "twitch", "dailymotion"}, "Baixa vídeo/mídia de qualquer link suportado")

	r.Register(&Command{
		Name: "pinterest", Aliases: []string{"pin"}, Category: "downloads",
		Description: "Baixa vídeo/imagem de link do Pinterest ou busca pins",
		Execute: func(ctx *Context) error {
			if ctx.Q == "" {
				return ctx.Reply("❗ Informe um link do Pinterest ou termo de busca.")
			}
			if strings.HasPrefix(ctx.Q, "http") {
				ctx.React("📥")
				pinURL := httpURLRE.FindString(ctx.Q)
				if pinURL == "" {
					pinURL = ctx.Q
				}
				// 1º PussyBox: pin de vídeo ou foto em alta, sem precisar de chave.
				if media, err := downloadPussyBoxMedia(pinURL, pussyboxWantAny, pussyboxMaxVideoBytes); err == nil && len(media.Data) > 512 {
					switch media.Kind {
					case "image":
						return ctx.SendImage(media.Data, "📌 Pinterest")
					case "audio":
						mp3, cerr := pussyboxMediaAsMP3(ctx, media)
						if cerr != nil {
							return ctx.Reply("❌ Erro ao converter para MP3: " + cerr.Error())
						}
						return ctx.SendAudio(mp3, false)
					default:
						return ctx.SendVideo(media.Data, "📌 Pinterest", false)
					}
				} else if err != nil {
					logger.Yellow("[PussyBox] Pinterest: %v (usando fallback)", err)
				}
				if ctx.Config.RapidAPIKey != "" {
					if data, isImg, err := downloadRapidSocialMedia(ctx.Config.RapidAPIKey, pinURL); err == nil && len(data) > 512 {
						if isImg {
							return ctx.SendImage(data, "📌 Pinterest")
						}
						return ctx.SendVideo(data, "📌 Pinterest", false)
					}
				}
				data, err := downloadVideoFromURLMode(ctx, pinURL, false)
				if err != nil {
					return ctx.Reply("❌ Erro ao baixar: " + err.Error())
				}
				return ctx.SendVideo(data, "📌 Pinterest", false)
			}
			return ctx.Reply("📌 Busca Pinterest: https://www.pinterest.com/search/pins/?q=" + strings.ReplaceAll(ctx.Q, " ", "%20"))
		},
	})

	// .spotify, .soundcloud e .pussybox (genérico) via PussyBox.
	registerPussyBox(r)
}
