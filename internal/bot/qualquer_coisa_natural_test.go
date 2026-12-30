package bot

import (
	"testing"

	"nyxbot-go/internal/commands"
)

// Além do catálogo: pedido de ação inventada vira [CMD:acao ...] (busca de
// GIF por descrição) e "gif de X" vira [CMD:gif X], já no parse natural.
// "Faz uma figurinha" continua indo pro sticker (precedência dos casos de
// figurinha, que vêm antes no switch).
func TestNaturalQualquerCoisa(t *testing.T) {
	reg := commands.NewRegistry()
	commands.RegisterAll(reg)
	c := &Client{registry: reg}

	cases := []struct {
		input string
		want  string
		ok    bool
	}{
		{"lunar faz um backflip", "acao", true},
		{"Lunar imita um gato", "acao", true},
		{"lunar finge que é uma galinha", "acao", true},
		{"lunar me manda um gif de gato", "gif", true},
		{"lunar faz uma figurinha dessa foto", "sticker", true},
		{"lunar faz um favor pra mim", "", false},
		{"o que é um gif?", "", false},
	}
	for _, tc := range cases {
		cmd, _, _, ok := c.parseNaturalCommand(tc.input)
		if ok != tc.ok || cmd != tc.want {
			t.Errorf("parseNaturalCommand(%q) = (%q, %v), want (%q, %v)", tc.input, cmd, ok, tc.want, tc.ok)
		}
	}
}
