package commands

import (
	"errors"
	"testing"
)

// Regressão: quando a RapidAPI estourava o timeout (20s) e o yt-dlp também
// falhava, o chat recebia só o "context deadline exceeded" da RapidAPI,
// escondendo a causa real do caminho principal.
func TestPlayFetchFinalErrorPrefersYtError(t *testing.T) {
	rapidErr := errors.New(`Get "https://youtube-mp3-audio-video-downloader.p.rapidapi.com/download-mp3/W1uBAwo2sFs": context deadline exceeded (Client.Timeout exceeded while awaiting headers)`)
	ytErr := errors.New("PussyBox (SOURCE_BLOCKED): YouTube block")

	if got := playFetchFinalError(rapidErr, ytErr); got != ytErr {
		t.Fatalf("com os dois erros, deveria mostrar o do yt-dlp/PussyBox; got %v", got)
	}
	if got := playFetchFinalError(rapidErr, nil); got != rapidErr {
		t.Fatalf("só com erro da RapidAPI, deveria mostrar ele; got %v", got)
	}
	if got := playFetchFinalError(nil, ytErr); got != ytErr {
		t.Fatalf("só com erro do yt-dlp, deveria mostrar ele; got %v", got)
	}
	if got := playFetchFinalError(nil, nil); got == nil {
		t.Fatal("sem nenhum erro registrado, deveria cair no genérico")
	}
}

func TestPussyboxFastForPlay(t *testing.T) {
	t.Setenv("PUSSYBOX_ENABLE", "")
	t.Setenv("PUSSYBOX_DISABLED", "")

	yes := []string{
		"https://www.youtube.com/watch?v=W1uBAwo2sFs",
		"https://youtu.be/W1uBAwo2sFs",
		"https://open.spotify.com/track/4RLp0EpcPdMHHoHmYIMWGH",
		"https://soundcloud.com/artist/track",
		"https://vt.tiktok.com/ZSGUL99vQ/",
	}
	for _, u := range yes {
		if !pussyboxFastForPlay(u) {
			t.Errorf("%q deveria começar o caminho yt junto com a RapidAPI", u)
		}
	}

	no := []string{
		"ytsearch1:matue vazio",
		"matue - vazio",
		"https://example.com/video.mp4",
		"",
	}
	for _, u := range no {
		if pussyboxFastForPlay(u) {
			t.Errorf("%q NÃO deveria ser fast-for-play", u)
		}
	}

	t.Setenv("PUSSYBOX_ENABLE", "0")
	if pussyboxFastForPlay("https://www.youtube.com/watch?v=W1uBAwo2sFs") {
		t.Fatal("com PUSSYBOX_ENABLE=0, nada deveria ser fast-for-play")
	}
}

// Pra link direto, quem recebe o link primeiro é o PussyBox: a vantagem dele
// sobre a RapidAPI tem que ser curta (ele responde em segundos; se não
// responder, a RapidAPI entra logo em seguida, sem esperar 10s).
func TestPussyboxPlayGraceBeatsRapidGrace(t *testing.T) {
	if pussyboxPlayGrace <= 0 || pussyboxPlayGrace >= rapidGracePeriod {
		t.Fatalf("pussyboxPlayGrace=%v deveria ser >0 e menor que rapidGracePeriod=%v",
			pussyboxPlayGrace, rapidGracePeriod)
	}
}
