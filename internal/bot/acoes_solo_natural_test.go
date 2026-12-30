package bot

import (
	"testing"

	"nyxbot-go/internal/commands"
)

// Pedidos de ação sozinha ("vai dormir", "vai comprar cigarro", "canta pra
// mim") devem virar a reação solo direto no parse natural, sem passar pela
// IA — e sem disparar quando a pessoa fala dela mesma.
func TestNaturalSoloActions(t *testing.T) {
	reg := commands.NewRegistry()
	commands.RegisterAll(reg)
	c := &Client{registry: reg}

	cases := []struct {
		input string
		want  string
		ok    bool
	}{
		{"lunar vai dormir", "dormir", true},
		{"Lunar vai comprar cigarro", "fumar", true},
		{"lunar canta pra mim", "cantar", true},
		{"lunar ri aí", "rir", true},
		{"lunar vai comer", "comer", true},
		{"lunar, o que é dormir?", "", false},
		{"lunar quero comer pizza", "", false},
		{"boa noite lunar", "", false},
		{"lunar, que mudança foi essa no grupo", "", false},
	}
	for _, tc := range cases {
		cmd, _, _, ok := c.parseNaturalCommand(tc.input)
		if ok != tc.ok || cmd != tc.want {
			t.Errorf("parseNaturalCommand(%q) = (%q, %v), want (%q, %v)", tc.input, cmd, ok, tc.want, tc.ok)
		}
	}
}
