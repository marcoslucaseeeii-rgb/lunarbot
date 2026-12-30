package commands

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// Regressões da auditoria: conteúdo vazio da IA estourava o Fields(w)[0] na
// forca; o enquete existia duas vezes (a de admin, com restrição, era
// sombreada pela de utilidades); nomes cortados por byte partiam runas.
func TestParseForcaWordEmptyContent(t *testing.T) {
	for _, in := range []string{"", "   ", " \n\t ", "!!"} {
		if got := parseForcaWord(in, ""); got != "" {
			t.Errorf("parseForcaWord(%q) = %q, want \"\"", in, got)
		}
	}
	if got := parseForcaWord("banana", ""); got != "BANANA" {
		t.Errorf("parseForcaWord(banana) = %q, want BANANA", got)
	}
	if got := parseForcaWord("casa grande", ""); got != "CASA" {
		t.Errorf("parseForcaWord(casa grande) = %q, want CASA (primeira palavra)", got)
	}
	if got := parseForcaWord("banana", "BANANA"); got != "" {
		t.Errorf("parseForcaWord devia rejeitar a palavra repetida, got %q", got)
	}
	if got := parseForcaWord("casa!", ""); got != "" {
		t.Errorf("parseForcaWord devia rejeitar caractere fora de A-Z, got %q", got)
	}
}

func TestTruncateRunesKeepsUTF8Intact(t *testing.T) {
	// 22 runas multibyte + cauda: cortar por byte partiria a última runa.
	in := strings.Repeat("ã", 22) + "bcdef"
	got := truncateRunes(in, 22)
	if !utf8.ValidString(got) {
		t.Fatalf("truncateRunes gerou UTF-8 inválido: %q", got)
	}
	if want := strings.Repeat("ã", 22) + "..."; got != want {
		t.Fatalf("truncateRunes = %q, want %q", got, want)
	}
	if got := truncateRunes("José", 22); got != "José" {
		t.Fatalf("string curta foi alterada: %q", got)
	}
	if got, want := truncateRunes(strings.Repeat("a", 23), 22), strings.Repeat("a", 22)+"..."; got != want {
		t.Fatalf("truncateRunes ascii = %q, want %q", got, want)
	}
}

func TestEnqueteRegisteredOnceWithAliases(t *testing.T) {
	sim := newCommandSimulation(t)
	cmd := sim.registry.Get("enquete")
	if cmd == nil {
		t.Fatal("comando enquete não registrado")
	}
	if got := sim.registry.Get("poll"); got != cmd {
		t.Error("alias poll não aponta para o enquete")
	}
	if got := sim.registry.Get("votacao"); got != cmd {
		t.Error("alias votacao não aponta para o enquete")
	}
}

func TestEnqueteRejectsEmptyOptions(t *testing.T) {
	sim := newCommandSimulation(t)
	// O bot de simulação tem Raw() nil de propósito: antes da correção,
	// qualquer um destes casos chegava ao BuildPollCreation/SendMessage.
	for _, q := range []string{"pergunta | |", "| sim | nao", "pergunta | só uma"} {
		ctx, bot := sim.newContext(0, commandSimulationCase{
			command: "enquete",
			query:   q,
			args:    strings.Fields(q),
			isGroup: true,
		})
		cmd := sim.registry.Get("enquete")
		if cmd == nil {
			t.Fatal("comando enquete não registrado")
		}
		if err := cmd.Execute(ctx); err != nil {
			t.Fatalf("enquete %q: erro inesperado: %v", q, err)
		}
		if !strings.Contains(bot.visibleText(), "enquete") {
			t.Errorf("enquete %q: esperava mensagem de uso, got %q", q, bot.visibleText())
		}
	}
}

func TestUpdateYtDlpRespectsTimeout(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake yt-dlp precisa de /bin/sh")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "yt-dlp"), []byte("#!/bin/sh\nexec sleep 5\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("YTDLP_AUTO_UPDATE", "1")
	prev := ytDlpUpdateTimeout
	ytDlpUpdateTimeout = 200 * time.Millisecond
	defer func() { ytDlpUpdateTimeout = prev }()

	start := time.Now()
	if err := UpdateYtDlp(); err == nil {
		t.Fatal("esperava erro de timeout, got nil")
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Fatalf("UpdateYtDlp demorou %s; o timeout não foi aplicado", elapsed)
	}
}
