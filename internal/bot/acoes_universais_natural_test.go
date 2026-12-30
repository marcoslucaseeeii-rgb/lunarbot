package bot

import (
	"testing"

	"nyxbot-go/internal/commands"
)

// Pedidos de reação sem alvo ("me abraça", "me beija") já caíam no parse
// natural, mas o comando respondia "Marque alguém". Agora executam sozinhos.
func TestNaturalReacoesSemAlvo(t *testing.T) {
	reg := commands.NewRegistry()
	commands.RegisterAll(reg)
	c := &Client{registry: reg}

	cases := []struct {
		input string
		want  string
		ok    bool
	}{
		{"lunar me abraça", "abraco", true},
		{"lunar me beija", "beijo", true},
		{"lunar dá um tapa", "tapa", true},
	}
	for _, tc := range cases {
		cmd, _, _, ok := c.parseNaturalCommand(tc.input)
		if ok != tc.ok || cmd != tc.want {
			t.Errorf("parseNaturalCommand(%q) = (%q, %v), want (%q, %v)", tc.input, cmd, ok, tc.want, tc.ok)
		}
	}
}
