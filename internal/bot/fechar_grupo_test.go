package bot

import (
	"strings"
	"testing"

	"nyxbot-go/internal/commands"
)

// Regressão do print: "Qual é o comado pra fechar o grupo?" (pergunta sobre
// o comando) e "Me fala a porra do comando de fechar o grupo" executaram o
// .fechar de verdade e fecharam o grupo duas vezes. Abrir/fechar só rodam
// com ordem explícita na mensagem atual — pergunta é só pergunta, nas duas
// vias (parse natural e tag da IA).
func TestPerguntaSobreComandoNaoFechaGrupo(t *testing.T) {
	reg := commands.NewRegistry()
	commands.RegisterAll(reg)
	c := &Client{registry: reg}

	orders := []struct {
		input string
		want  string
	}{
		{"lunar fecha o grupo", "fechar"},
		{"lunar abre o grupo", "abrir"},
		{"pode fechar o grupo", "fechar"},
		{"quero que você feche o grupo", "fechar"},
	}
	for _, tc := range orders {
		cmd, _, _, ok := c.parseNaturalCommand(tc.input)
		if !ok || cmd != tc.want {
			t.Errorf("ordem %q = (%q, %v), want (%q, true)", tc.input, cmd, ok, tc.want)
		}
	}

	questions := []string{
		"Qual é o comado pra fechar o grupo?",
		"Me fala a porra do comando de fechar o grupo",
		"o que é fechar o grupo?",
		"como abre o grupo?",
		"não fecha o grupo",
		"Ue",
	}
	for _, q := range questions {
		if cmd, _, _, ok := c.parseNaturalCommand(q); ok {
			t.Errorf("pergunta %q não devia executar comando, executou %q", q, cmd)
		}
	}

	// Via IA: a tag também exige ordem explícita na mensagem atual.
	if aiCommandAllowedByCurrentMessage("fechar", "Qual é o comando pra fechar o grupo?") {
		t.Error("tag [CMD:fechar] em pergunta devia ser rejeitada")
	}
	if aiCommandAllowedByCurrentMessage("abrir", "Ue") {
		t.Error("tag [CMD:abrir] num 'Ue' devia ser rejeitada")
	}
	if !aiCommandAllowedByCurrentMessage("fechar", "lunar fecha o grupo") {
		t.Error("ordem explícita devia liberar a tag fechar")
	}
	if !aiCommandAllowedByCurrentMessage("abrir", "abre o grupo") {
		t.Error("ordem explícita devia liberar a tag abrir")
	}
	if reply := aiCommandRejectionReply("fechar"); !strings.Contains(reply, "não fechei") {
		t.Errorf("rejeição precisa deixar claro que não fechou: %q", reply)
	}
}
