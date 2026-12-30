package commands

import (
	"strings"
	"testing"
)

// Regressão: `.dancar` sem alvo respondia "Marque ou responda alguém", então
// "dança aí, Lunar" nunca dançava — a persona acabava emitindo um download
// sem URL e o chat recebia "Informe uma URL válida". Agora a dança é solo:
// sem GIF (transporte bloqueado na simulação) cai para a legenda em texto.
func TestDancarSoloSemAlvo(t *testing.T) {
	sim := newCommandSimulation(t)
	ctx, bot := sim.newContext(0, commandSimulationCase{command: "dancar", isGroup: true})
	cmd := sim.registry.Get("dancar")
	if cmd == nil {
		t.Fatal("comando dancar não registrado")
	}
	if err := cmd.Execute(ctx); err != nil {
		t.Fatalf("dancar solo: erro inesperado: %v", err)
	}
	text := bot.visibleText()
	if strings.Contains(text, "Marque ou responda") {
		t.Errorf("dança solo não devia pedir alvo, got %q", text)
	}
	if !strings.Contains(text, "dançou") {
		t.Errorf("esperava legenda da dança solo, got %q", text)
	}
}
