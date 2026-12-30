package commands

import (
	"strings"
	"testing"
)

// Ações sozinhas: sem alvo, a reação executa e manda o GIF/legenda em vez de
// responder "Marque ou responda alguém". Com o transporte bloqueado da
// simulação, o GIF não vem e cai para a legenda em texto — é ela que o
// teste confere.
func TestAcoesSoloSemAlvo(t *testing.T) {
	sim := newCommandSimulation(t)
	cases := []struct {
		cmd  string
		want string
	}{
		{"dormir", "foi dormir"},
		{"fumar", "cigarro"},
		{"cantar", "cantou pra"},
		{"rir", "riu muito"},
		{"beber", "beber um gelado"},
		{"comer", "comer um lanche"},
		{"pensar", "pensando em"},
		{"acenar", "acenou pra"},
	}
	for _, tc := range cases {
		ctx, bot := sim.newContext(0, commandSimulationCase{command: tc.cmd, isGroup: true})
		cmd := sim.registry.Get(tc.cmd)
		if cmd == nil {
			t.Fatalf("comando %s não registrado", tc.cmd)
		}
		if err := cmd.Execute(ctx); err != nil {
			t.Fatalf("%s solo: erro inesperado: %v", tc.cmd, err)
		}
		text := bot.visibleText()
		if strings.Contains(text, "Marque ou responda") {
			t.Errorf("%s solo pediu alvo: %q", tc.cmd, text)
		}
		if !strings.Contains(text, tc.want) {
			t.Errorf("%s solo: esperava %q na saída, got %q", tc.cmd, tc.want, text)
		}
	}
}
