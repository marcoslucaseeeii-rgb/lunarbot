package bot

import (
	"testing"

	"nyxbot-go/internal/commands"
)

// Regressão: "Lunar dança aí remexe o popo" caía na persona, que emitia uma
// tag de download sem URL e o chat recebia "Informe uma URL válida". Agora o
// pedido de dança vira o comando dancar (sozinho, sem alvo) já no parse
// natural, sem precisar da IA.
func TestNaturalDanceCommand(t *testing.T) {
	reg := commands.NewRegistry()
	commands.RegisterAll(reg)
	c := &Client{registry: reg}

	cases := []struct {
		input string
		want  string
		ok    bool
	}{
		{"Lunar dança aí remexe o popo", "dancar", true},
		{"lunar dança", "dancar", true},
		{"Lunar faz uma dancinha aí", "dancar", true},
		{"lunar remexe pra mim", "dancar", true},
		{"lunar, o que é dança?", "", false},
		{"lunar, que mudança foi essa no grupo", "", false},
		{"aquela dança do vídeo ficou muito legal né", "", false},
	}
	for _, tc := range cases {
		cmd, _, _, ok := c.parseNaturalCommand(tc.input)
		if ok != tc.ok || cmd != tc.want {
			t.Errorf("parseNaturalCommand(%q) = (%q, %v), want (%q, %v)", tc.input, cmd, ok, tc.want, tc.ok)
		}
	}
}

func TestPersonaDownloadWithoutURLBlocked(t *testing.T) {
	for _, cmd := range []string{"tiktok", "instagram", "facebook", "x", "kwai", "baixar", "spotify", "soundcloud", "pussybox"} {
		if !personaDownloadNeedsURL(cmd) {
			t.Errorf("personaDownloadNeedsURL(%q) = false, devia exigir URL", cmd)
		}
	}
	// play/pinterest aceitam busca; dancar/menu não são download.
	for _, cmd := range []string{"play", "ytmp4", "pinterest", "dancar", "menu"} {
		if personaDownloadNeedsURL(cmd) {
			t.Errorf("personaDownloadNeedsURL(%q) = true, mas devia ser false", cmd)
		}
	}
	if personaArgsHaveURL("dança aí remexe o popo") {
		t.Error("frase sem link foi tomada como URL")
	}
	if !personaArgsHaveURL("https://www.tiktok.com/@x/video/1") {
		t.Error("URL real não reconhecida")
	}
}
