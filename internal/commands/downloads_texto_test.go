package commands

import (
	"errors"
	"strings"
	"testing"
)

func TestAsksForAudioIgnoresLinkText(t *testing.T) {
	if asksForAudio(".tiktok https://vm.tiktok.com/audio-mp3") {
		t.Error("palavras dentro do link não pedem áudio")
	}
	if !asksForAudio(".tiktok https://vm.tiktok.com/x mp3") {
		t.Error("mp3 fora do link deve pedir áudio")
	}
}

func TestYtDlpFailureKeepsOnlyTheError(t *testing.T) {
	out := []byte("[youtube] baixando\nERROR: vídeo privado\n[debug] fim")
	if got := ytDlpFailure(out, errors.New("exit 1")); got != "ERROR: vídeo privado" {
		t.Fatalf("got %q", got)
	}
	if got := ytDlpFailure([]byte(strings.Repeat("x", 900)), errors.New("exit 1")); len(got) > 210 {
		t.Fatalf("mensagem longa demais: %d", len(got))
	}
}
