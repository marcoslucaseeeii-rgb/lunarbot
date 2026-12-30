package bot

import (
	"testing"

	"nyxbot-go/internal/commands"
)

// Regressão dos prints: "eu sou seu pai" (afirmação, sem pedido) fazia a IA
// soltar [CMD:dancar] e o chat recebia um GIF de dança perdido. A guarda só
// deixa a tag de ação passar com pedido real na mensagem atual.
func TestPersonaActionGuard(t *testing.T) {
	reg := commands.NewRegistry()
	commands.RegisterAll(reg)

	cases := []struct {
		cmd  string
		body string
		want bool
	}{
		{"dancar", "@Lunar eu sou seu pai.", false},
		{"dancar", "Lunar dança aí remexe o popo", true},
		{"abraco", "lunar me abraça", true},
		{"beijo", "lunar manda um beijo pra ele", true},
		{"agarrar", "Pega o 38 lunar", true},
		{"dormir", "lunar vai dormir", true},
		{"tapa", "lunar dá um tapa no neto", true},
		{"acao", "lunar faz um backflip", true},
		{"acao", "eu sou seu pai", false},
		{"rir", "kkkk muito engraçado", false},
	}
	for _, tc := range cases {
		cmd := reg.Get(tc.cmd)
		if cmd == nil {
			t.Fatalf("comando %s não registrado", tc.cmd)
		}
		if got := personaActionRequested(cmd.Name, cmd.Aliases, tc.body); got != tc.want {
			t.Errorf("personaActionRequested(%s, %q) = %v, want %v", tc.cmd, tc.body, got, tc.want)
		}
	}

	// A guarda vale só pra família visual (resenha); download/admin ficam
	// com as guardas próprias.
	if !isPersonaActionCategory(reg.Get("dancar").Category) {
		t.Error("dancar devia ser categoria de ação vigiada")
	}
	if isPersonaActionCategory(reg.Get("tiktok").Category) {
		t.Error("tiktok não devia cair na guarda de ação")
	}
}
