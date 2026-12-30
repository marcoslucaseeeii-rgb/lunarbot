package bot

import (
	"testing"

	"nyxbot-go/internal/commands"
)

// Regressão do print: "Tu nem dorme tu é IA" (zoação sobre ela, respondendo
// à mensagem dela) executava o .dormir porque o detector de imperativo
// casava "dorme" no meio da frase. Pedido de ação precisa ser direcionado a
// ela: menção ao nome, verbo abrindo a frase ou "me + verbo". Verbo negado
// ("nem dorme", "tu nem dança") nunca é pedido.
func TestAcaoSoComPedidoDirecionado(t *testing.T) {
	reg := commands.NewRegistry()
	commands.RegisterAll(reg)
	c := &Client{registry: reg}

	cases := []struct {
		input string
		want  string
		ok    bool
	}{
		{"Tu nem dorme tu é IA", "", false},
		{"tu nem dança", "", false},
		{"lunar, tu nem dança", "", false},
		{"dorme aí", "dormir", true},
		{"lunar dorme aí", "dormir", true},
		{"dança aí", "dancar", true},
		{"me abraça", "abraco", true},
	}
	for _, tc := range cases {
		cmd, _, _, ok := c.parseNaturalCommand(tc.input)
		if ok != tc.ok || cmd != tc.want {
			t.Errorf("parseNaturalCommand(%q) = (%q, %v), want (%q, %v)", tc.input, cmd, ok, tc.want, tc.ok)
		}
	}
}
