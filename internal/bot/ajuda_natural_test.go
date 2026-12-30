package bot

import (
	"testing"

	"nyxbot-go/internal/commands"
)

// Regressão do print: "Ajuda nós ai lunar" (verbo no começo, lunar no fim)
// era tratado como comando .menu com argumento "nós ai" e respondia
// "Categoria ou comando nós ai não encontrado" no meio de uma conversa
// séria. O nome do comando só conta depois da menção, e "ajuda <objeto>"
// logo após a menção é frase, não o comando de ajuda.
func TestAjudaEhVerboNaoComando(t *testing.T) {
	reg := commands.NewRegistry()
	commands.RegisterAll(reg)
	c := &Client{registry: reg}

	cases := []struct {
		input string
		want  string
		ok    bool
	}{
		{"Ajuda nós ai lunar", "", false},
		{"lunar ajuda nós nessa", "", false},
		{"lunar ajuda", "ajuda", true},
		{"lunar menu", "menu", true},
		{"fala lunar menu", "menu", true},
	}
	for _, tc := range cases {
		cmd, _, _, ok := c.parseNaturalCommand(tc.input)
		if ok != tc.ok || cmd != tc.want {
			t.Errorf("parseNaturalCommand(%q) = (%q, %v), want (%q, %v)", tc.input, cmd, ok, tc.want, tc.ok)
		}
	}
}
