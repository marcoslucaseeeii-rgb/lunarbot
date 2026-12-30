package bot

import (
	"testing"

	"nyxbot-go/internal/commands"
)

// Regressão dos prints: "Faz uma tabela de quem é o mais gay do grupo" rodou
// o medidor individual na mensagem citada (ela mesma, 7%) com número cru no
// card, e "Rank gay lunar" virou um rankde com título "GAY LUNAR" (o
// "lunar" vocativo vazava pro tema e furava o filtro do rank gay).
func TestNaturalTabelaViraRankingDoGrupo(t *testing.T) {
	reg := commands.NewRegistry()
	commands.RegisterAll(reg)
	c := &Client{registry: reg}

	cases := []struct {
		input string
		want  string
		wantQ string
		ok    bool
	}{
		{"Faz uma tabela de quem é o mais gay do grupo", "rankgay", "", true},
		{"Rank gay lunar", "rankgay", "", true},
		{"quem é o mais corno do grupo?", "rankcorno", "", true},
		{"lunar faz uma tabela de vilão do grupo", "rankde", "vilão", true},
		{"essa tabela aqui é bonita", "", "", false},
		{"o que é tabela gay?", "", "", false},
	}
	for _, tc := range cases {
		cmd, _, q, ok := c.parseNaturalCommand(tc.input)
		if ok != tc.ok || cmd != tc.want || q != tc.wantQ {
			t.Errorf("parseNaturalCommand(%q) = (%q, %q, %v), want (%q, %q, %v)",
				tc.input, cmd, q, ok, tc.want, tc.wantQ, tc.ok)
		}
	}
}

func TestCleanRankThemeText(t *testing.T) {
	cases := map[string]string{
		"gay lunar":             "gay",
		"gay do grupo":          "gay",
		"dos melhores suporte":  "melhores suporte",
		"melhor gosto pra música": "melhor gosto pra música",
	}
	for in, want := range cases {
		if got := cleanRankThemeText(in); got != want {
			t.Errorf("cleanRankThemeText(%q) = %q, want %q", in, got, want)
		}
	}
}
