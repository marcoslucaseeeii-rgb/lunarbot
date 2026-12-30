package commands

import (
	"strings"
	"testing"
)

// Toda reação funciona sem alvo: usa a frase Solo da spec ou o verbo com
// quem pediu ("Lunar beijou @você!"). Com o transporte bloqueado, o GIF não
// vem e cai para a legenda — é ela que o teste confere.
func TestTodasReacoesFuncionamSozinhas(t *testing.T) {
	sim := newCommandSimulation(t)
	cases := []struct {
		cmd  string
		want string
	}{
		{"beijo", "beijou"},
		{"abraco", "abraçou"},
		{"tapa", "deu um tapa em"},
		{"soco", "deu um soco em"},
		{"matar", "eliminou"},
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

// .acao: sem descrição pede uso; sem chave/busca falha de forma honesta em
// vez de fingir que fez.
func TestAcaoLivreValidaEntrada(t *testing.T) {
	sim := newCommandSimulation(t)

	ctx, bot := sim.newContext(0, commandSimulationCase{command: "acao", isGroup: true})
	cmd := sim.registry.Get("acao")
	if cmd == nil {
		t.Fatal("comando acao não registrado")
	}
	if err := cmd.Execute(ctx); err != nil {
		t.Fatalf("acao sem descrição: erro inesperado: %v", err)
	}
	if !strings.Contains(bot.visibleText(), "Informe a ação") {
		t.Errorf("acao sem descrição: esperava pedido de uso, got %q", bot.visibleText())
	}

	ctx, bot = sim.newContext(0, commandSimulationCase{command: "acao", query: "backflip", args: []string{"backflip"}, isGroup: true})
	if err := cmd.Execute(ctx); err != nil {
		t.Fatalf("acao backflip: erro inesperado: %v", err)
	}
	if !strings.Contains(bot.visibleText(), "Não achei um GIF") {
		t.Errorf("acao sem busca disponível: esperava aviso honesto, got %q", bot.visibleText())
	}
}
