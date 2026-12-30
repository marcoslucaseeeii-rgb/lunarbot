package commands

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// Fake hermético do PussyBox: nenhum teste aqui toca a rede de verdade.
type pussyboxFake struct {
	mode       string // "post", "jobparts", "jobdone", "unsupported", "ratelimited", "jobfailed"
	detailKind string // "video", "image", "spotify"

	videoData []byte
	audioData []byte
	imageData []byte

	mu            sync.Mutex
	polls         int
	createBody    string
	cancelledJobs int
}

func newPussyBoxFake(mode, detailKind string) *pussyboxFake {
	return &pussyboxFake{
		mode:       mode,
		detailKind: detailKind,
		videoData:  bytes.Repeat([]byte("pbvideo"), 700),
		audioData:  bytes.Repeat([]byte("pbaudio"), 300),
		imageData:  bytes.Repeat([]byte("pbimage"), 300),
	}
}

func (f *pussyboxFake) counts() (int, string, int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.polls, f.createBody, f.cancelledJobs
}

func pussyboxFakeWriteJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func (f *pussyboxFake) handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		base := "http://" + r.Host
		path := r.URL.Path

		switch {
		case r.Method == http.MethodPost && path == "/api/v1/jobs":
			body, _ := io.ReadAll(r.Body)
			f.mu.Lock()
			f.createBody = string(body)
			f.mu.Unlock()
			switch f.mode {
			case "unsupported":
				pussyboxFakeWriteJSON(w, 422, map[string]any{
					"success": false, "status": "UNSUPPORTED_LINK",
					"message": "This link is not supported", "solution": "Use a public post link",
				})
			case "ratelimited":
				w.Header().Set("Retry-After", "30")
				pussyboxFakeWriteJSON(w, 429, map[string]any{
					"success": false, "status": "RATE_LIMITED",
					"message": "Too many requests in a short time", "solution": "Wait a few minutes and try again",
				})
			case "post":
				pussyboxFakeWriteJSON(w, 200, map[string]any{
					"success": true,
					"job":     map[string]any{"id": "job123", "state": "working", "progress": 0.5},
					"post": map[string]any{
						"id": "post123", "platform": "pinterest", "type": "video",
						"page": base + "/pinterest/post123",
						"api":  base + "/api/v1/posts/post123",
					},
				})
			case "summarypost":
				// Formato REAL do resumo pós-job (bug pego em produção): media é
				// contagem e audio é bool. O parser antigo falhava o decode
				// inteiro (HTTP 200) e jogava fora o download já feito.
				pussyboxFakeWriteJSON(w, 200, map[string]any{
					"success": true,
					"job":     map[string]any{"id": "job123", "state": "done", "progress": 1},
					"post": map[string]any{
						"id": "post123", "platform": "youtube", "type": "video",
						"username": "camila", "media": 1, "audio": true,
						"page": base + "/youtube/post123",
						"api":  base + "/api/v1/posts/post123",
					},
					"ready": []string{"info", "video", "audio"},
				})
			default: // jobparts, jobdone, jobfailed: começa como job assíncrono
				pussyboxFakeWriteJSON(w, 202, map[string]any{
					"success": true,
					"job":     map[string]any{"id": "job123", "state": "queued", "progress": 0},
					"status":  base + "/api/v1/jobs/job123",
				})
			}
			return

		case r.Method == http.MethodPost && strings.HasSuffix(path, "/cancel"):
			f.mu.Lock()
			f.cancelledJobs++
			f.mu.Unlock()
			pussyboxFakeWriteJSON(w, 200, map[string]any{"success": true, "stopped": true, "state": "failed"})
			return

		case r.Method == http.MethodGet && strings.HasPrefix(path, "/api/v1/jobs/"):
			f.mu.Lock()
			f.polls++
			n := f.polls
			f.mu.Unlock()
			switch f.mode {
			case "jobfailed":
				pussyboxFakeWriteJSON(w, 200, map[string]any{
					"success": false, "status": "MEDIA_DOWNLOAD_FAILED",
					"message":  "The media could not be downloaded from the source",
					"solution": "Try again in a few minutes",
					"job":      map[string]any{"id": "job123", "state": "failed"},
				})
			case "jobparts":
				if n < 2 {
					pussyboxFakeWriteJSON(w, 200, map[string]any{
						"success": true,
						"job":     map[string]any{"id": "job123", "state": "working", "progress": 0.4},
						"ready":   []string{"info"},
						"parts": map[string]any{
							"info":  map[string]any{"state": "ready", "title": "Pin legal"},
							"video": map[string]any{"state": "working"},
						},
					})
					return
				}
				pussyboxFakeWriteJSON(w, 200, map[string]any{
					"success": true,
					"job":     map[string]any{"id": "job123", "state": "working", "progress": 0.8},
					"ready":   []string{"info", "video"},
					"parts": map[string]any{
						"video": map[string]any{
							"state": "ready", "final": false,
							"files": []any{map[string]any{
								"type": "video", "name": "pin.mp4", "contentType": "video/mp4",
								"size": len(f.videoData), "url": base + "/media/video.mp4",
								"downloadUrl": base + "/media/video.mp4?download=1",
							}},
						},
					},
				})
			case "jobdone":
				pussyboxFakeWriteJSON(w, 200, map[string]any{
					"success": true,
					"job":     map[string]any{"id": "job123", "state": "done", "progress": 1},
					"post": map[string]any{
						"id": "post123", "platform": "pinterest", "type": "video",
						"api": base + "/api/v1/posts/post123",
					},
				})
			default:
				pussyboxFakeWriteJSON(w, 200, map[string]any{
					"success": true,
					"job":     map[string]any{"id": "job123", "state": "working", "progress": 0.1},
				})
			}
			return

		case r.Method == http.MethodGet && strings.HasPrefix(path, "/api/v1/posts/"):
			var post map[string]any
			switch f.detailKind {
			case "image":
				post = map[string]any{
					"type": "post", "provider": "pinterest", "postType": "photo",
					"id": "123", "title": "Foto do pin",
					"media": []any{map[string]any{
						"role": "image", "name": "pin.jpg", "contentType": "image/jpeg",
						"size": len(f.imageData), "url": base + "/media/image.jpg",
						"downloadUrl": base + "/media/image.jpg?download=1",
					}},
				}
			case "spotify":
				post = map[string]any{
					"type": "audio", "provider": "spotify", "postType": "audio",
					"id": "track1", "title": "Índios",
					"music": map[string]any{
						"kind": "album",
						"tracks": []any{
							map[string]any{"title": "Índios", "audio": map[string]any{
								"url": base + "/media/track.m4a", "downloadUrl": base + "/media/track.m4a?download=1",
								"size": len(f.audioData),
							}},
							map[string]any{"title": "Outra", "audio": map[string]any{
								"url": base + "/media/track.m4a", "size": len(f.audioData),
							}},
						},
					},
				}
			default: // "video": mídia de vídeo + áudio separado
				post = map[string]any{
					"type": "post", "provider": "pinterest", "postType": "video",
					"id": "123", "title": "Pin legal", "caption": "Pin legal",
					"media": []any{map[string]any{
						"role": "video", "name": "pin.mp4", "contentType": "video/mp4",
						"size": len(f.videoData), "url": base + "/media/video.mp4",
						"downloadUrl": base + "/media/video.mp4?download=1",
					}},
					"audio": map[string]any{
						"role": "audio", "name": "pin-audio.mp3", "contentType": "audio/mpeg",
						"url": base + "/media/audio.mp3", "downloadUrl": base + "/media/audio.mp3?download=1",
					},
				}
			}
			pussyboxFakeWriteJSON(w, 200, map[string]any{"success": true, "post": post})
			return

		case r.Method == http.MethodGet && strings.HasPrefix(path, "/media/"):
			var data []byte
			switch {
			case strings.Contains(path, "video"):
				data = f.videoData
			case strings.Contains(path, "image"):
				data = f.imageData
			default:
				data = f.audioData
			}
			w.Header().Set("Content-Type", "application/octet-stream")
			_, _ = w.Write(data)
			return
		}
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"success":false,"status":"PAGE_NOT_FOUND","message":"not here"}`)
	})
}

func pussyboxTestClient(t *testing.T, fake *pussyboxFake) *pussyboxClient {
	t.Helper()
	srv := httptest.NewServer(fake.handler())
	t.Cleanup(srv.Close)
	return &pussyboxClient{
		base:         srv.URL,
		http:         srv.Client(),
		quality:      "medium",
		pollInterval: time.Millisecond,
		timeout:      5 * time.Second,
	}
}

func TestPussyBoxSupportedURL(t *testing.T) {
	yes := []string{
		"https://www.pinterest.com/pin/123456789/",
		"https://pin.it/abc123",
		"https://www.pinterest.com.br/pin/123/",
		"https://open.spotify.com/track/4RLp0EpcPdMHHoHmYIMWGH",
		"https://spotify.link/xyz",
		"https://soundcloud.com/artist/track",
		"https://on.soundcloud.com/xyz",
		"https://vt.tiktok.com/ZSGUL99vQ/",
		"https://www.tiktok.com/@user/video/123",
		"https://www.instagram.com/reel/Dg5Kh6DBRRP/",
		"https://x.com/user/status/123",
		"https://twitter.com/user/status/123",
		"https://www.threads.com/@user/post/abc",
		"https://www.kwai.com/@user/video/123",
		"https://youtu.be/VgUk16_bdhw",
		"https://www.youtube.com/shorts/aqz-KE-bpKQ",
		"https://music.youtube.com/watch?v=VgUk16_bdhw",
	}
	for _, u := range yes {
		if !pussyboxSupportedURL(u) {
			t.Errorf("%q deveria ser suportado pelo PussyBox", u)
		}
	}
	no := []string{
		"https://www.facebook.com/watch/?v=123", // PussyBox não lista o Facebook
		"https://www.reddit.com/r/x/comments/abc",
		"https://vimeo.com/123456",
		"https://www.pornhub.com/view_video.php?viewkey=ph5",
		"https://example.com/video.mp4",
		"https://fake-tiktok.com/video/1",
		"https://tiktok.com.evil.example/video/1",
		"não é um link",
		"",
	}
	for _, u := range no {
		if pussyboxSupportedURL(u) {
			t.Errorf("%q NÃO deveria ser suportado pelo PussyBox", u)
		}
	}
}

func TestPussyBoxDownloadVideoFromPostDetail(t *testing.T) {
	fake := newPussyBoxFake("post", "video")
	c := pussyboxTestClient(t, fake)

	media, err := c.download("https://www.pinterest.com/pin/123/", pussyboxWantVideo, pussyboxMaxVideoBytes)
	if err != nil {
		t.Fatalf("download: %v", err)
	}
	if media.Kind != "video" || !bytes.Equal(media.Data, fake.videoData) {
		t.Fatalf("mídia inesperada: kind=%q len=%d", media.Kind, len(media.Data))
	}
	if media.Title != "Pin legal" {
		t.Fatalf("título = %q, quer %q", media.Title, "Pin legal")
	}
	_, body, _ := fake.counts()
	if strings.Contains(body, `"wait"`) || !strings.Contains(body, `"quality":"medium"`) {
		t.Fatalf("corpo do job deveria ir sem wait (polling) e com quality: %s", body)
	}
	if !strings.Contains(body, "pinterest.com/pin/123") {
		t.Fatalf("job criado com a URL errada: %s", body)
	}

	// Pedindo áudio, o mesmo post entrega a faixa separada (MP3).
	audio, err := c.download("https://vt.tiktok.com/ZSGUL99vQ/", pussyboxWantAudio, pussyboxMaxAudioBytes)
	if err != nil {
		t.Fatalf("download áudio: %v", err)
	}
	if audio.Kind != "audio" || !bytes.Equal(audio.Data, fake.audioData) {
		t.Fatalf("áudio inesperado: kind=%q len=%d", audio.Kind, len(audio.Data))
	}
}

func TestPussyBoxDownloadImagePost(t *testing.T) {
	fake := newPussyBoxFake("post", "image")
	c := pussyboxTestClient(t, fake)

	media, err := c.download("https://www.pinterest.com/pin/999/", pussyboxWantAny, pussyboxMaxVideoBytes)
	if err != nil {
		t.Fatalf("download: %v", err)
	}
	if media.Kind != "image" || !bytes.Equal(media.Data, fake.imageData) {
		t.Fatalf("mídia inesperada: kind=%q len=%d", media.Kind, len(media.Data))
	}
}

func TestPussyBoxDownloadSpotifyTrackAudio(t *testing.T) {
	fake := newPussyBoxFake("post", "spotify")
	c := pussyboxTestClient(t, fake)

	media, err := c.download("https://open.spotify.com/track/4RLp0EpcPdMHHoHmYIMWGH", pussyboxWantAudio, pussyboxMaxAudioBytes)
	if err != nil {
		t.Fatalf("download: %v", err)
	}
	if media.Kind != "audio" || !bytes.Equal(media.Data, fake.audioData) {
		t.Fatalf("áudio inesperado: kind=%q len=%d", media.Kind, len(media.Data))
	}
	if media.TrackCount != 2 {
		t.Fatalf("TrackCount = %d, quer 2 (álbum)", media.TrackCount)
	}
}

func TestPussyBoxPollsPartsUntilReady(t *testing.T) {
	fake := newPussyBoxFake("jobparts", "video")
	c := pussyboxTestClient(t, fake)

	media, err := c.download("https://www.instagram.com/reel/Dg5Kh6DBRRP/", pussyboxWantVideo, pussyboxMaxVideoBytes)
	if err != nil {
		t.Fatalf("download: %v", err)
	}
	if media.Kind != "video" || !bytes.Equal(media.Data, fake.videoData) {
		t.Fatalf("mídia inesperada: kind=%q len=%d", media.Kind, len(media.Data))
	}
	if polls, _, _ := fake.counts(); polls != 2 {
		t.Fatalf("polls = %d, quer 2 (baixa assim que a part fica pronta)", polls)
	}
}

func TestPussyBoxPollsUntilDoneThenReadsPost(t *testing.T) {
	fake := newPussyBoxFake("jobdone", "image")
	c := pussyboxTestClient(t, fake)

	media, err := c.download("https://pin.it/abc123", pussyboxWantAny, pussyboxMaxVideoBytes)
	if err != nil {
		t.Fatalf("download: %v", err)
	}
	if media.Kind != "image" || !bytes.Equal(media.Data, fake.imageData) {
		t.Fatalf("mídia inesperada: kind=%q len=%d", media.Kind, len(media.Data))
	}
}

func TestPussyBoxErrors(t *testing.T) {
	cases := []struct {
		name    string
		mode    string
		wantErr string
	}{
		{"link não suportado", "unsupported", "UNSUPPORTED_LINK"},
		{"limite de requisições", "ratelimited", "RATE_LIMITED"},
		{"job falhou na fonte", "jobfailed", "MEDIA_DOWNLOAD_FAILED"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fake := newPussyBoxFake(tc.mode, "video")
			c := pussyboxTestClient(t, fake)
			_, err := c.download("https://www.pinterest.com/pin/123/", pussyboxWantAny, pussyboxMaxVideoBytes)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("erro = %v, quer conter %q", err, tc.wantErr)
			}
		})
	}
}

func TestPussyBoxFileTooLarge(t *testing.T) {
	fake := newPussyBoxFake("post", "video")
	c := pussyboxTestClient(t, fake)

	_, err := c.download("https://www.pinterest.com/pin/123/", pussyboxWantVideo, 1024)
	if err == nil || !strings.Contains(err.Error(), "grande demais") {
		t.Fatalf("erro = %v, quer 'grande demais'", err)
	}
}

func TestPussyBoxEnvHelpers(t *testing.T) {
	t.Setenv("PUSSYBOX_API_URL", "")
	if got := pussyboxBaseURL(); got != "https://pussybox.moe" {
		t.Fatalf("base padrão = %q", got)
	}
	t.Setenv("PUSSYBOX_API_URL", "https://example.com/pb/")
	if got := pussyboxBaseURL(); got != "https://example.com/pb" {
		t.Fatalf("base com barra final = %q", got)
	}

	t.Setenv("PUSSYBOX_ENABLE", "0")
	t.Setenv("PUSSYBOX_DISABLED", "")
	if pussyboxEnabled() {
		t.Fatal("PUSSYBOX_ENABLE=0 deveria desativar")
	}
	t.Setenv("PUSSYBOX_ENABLE", "1")
	if !pussyboxEnabled() {
		t.Fatal("PUSSYBOX_ENABLE=1 deveria ativar")
	}
	t.Setenv("PUSSYBOX_DISABLED", "1")
	if pussyboxEnabled() {
		t.Fatal("PUSSYBOX_DISABLED=1 deveria desativar")
	}

	t.Setenv("PUSSYBOX_QUALITY", "")
	if got := pussyboxQuality(); got != "medium" {
		t.Fatalf("qualidade padrão = %q, quer medium", got)
	}
	t.Setenv("PUSSYBOX_QUALITY", "ULTRA")
	if got := pussyboxQuality(); got != "ultra" {
		t.Fatalf("qualidade ULTRA = %q, quer ultra", got)
	}
	t.Setenv("PUSSYBOX_QUALITY", "banana")
	if got := pussyboxQuality(); got != "medium" {
		t.Fatalf("qualidade inválida = %q, quer medium", got)
	}
}

func TestPussyBoxCommandsRegistered(t *testing.T) {
	reg := NewRegistry()
	RegisterAll(reg)

	for _, name := range []string{"pussybox", "spotify", "soundcloud"} {
		if reg.Get(name) == nil {
			t.Fatalf("comando %q não registrado", name)
		}
		if reg.Get(name).Category != "downloads" {
			t.Fatalf("comando %q fora da categoria downloads", name)
		}
	}
	if reg.Get("pbdl") != reg.Get("pussybox") {
		t.Fatal("alias pbdl deveria apontar pro .pussybox")
	}
	// .pb já é o filtro preto-e-branco de mídia: não pode ser roubado.
	if pb := reg.Get("pb"); pb == nil || pb.Name != "pb" {
		t.Fatal(".pb (preto e branco) foi quebrado pelo PussyBox")
	}
}

func TestPussyBoxAudioToMP3Passthrough(t *testing.T) {
	data := bytes.Repeat([]byte("x"), 4096)
	mp3 := pussyboxMedia{Data: data, Kind: "audio", ContentType: "audio/mpeg", Name: "musica.mp3"}
	if got := pussyboxAudioToMP3(t.TempDir(), mp3); !bytes.Equal(got, data) {
		t.Fatal("MP3 já pronto não deveria passar pelo ffmpeg")
	}
	video := pussyboxMedia{Data: data, Kind: "video", ContentType: "video/mp4", Name: "v.mp4"}
	if got := pussyboxAudioToMP3(t.TempDir(), video); !bytes.Equal(got, data) {
		t.Fatal("não-áudio não deveria ser convertido aqui")
	}
}

// Regressão do log de produção: a criação do job voltou HTTP 200 com o post
// em formato de resumo ({"media":1,"audio":true,...}) e o decode falhava
// inteiro — "resposta inválida ao criar o job". Tem que seguir pro detalhe.
func TestPussyBoxSummaryPostShape(t *testing.T) {
	fake := newPussyBoxFake("summarypost", "video")
	c := pussyboxTestClient(t, fake)

	media, err := c.download("https://www.youtube.com/watch?v=W1uBAwo2sFs", pussyboxWantAudio, pussyboxMaxAudioBytes)
	if err != nil {
		t.Fatalf("download com post-resumo: %v", err)
	}
	if media.Kind != "audio" || !bytes.Equal(media.Data, fake.audioData) {
		t.Fatalf("áudio inesperado: kind=%q len=%d", media.Kind, len(media.Data))
	}
}
