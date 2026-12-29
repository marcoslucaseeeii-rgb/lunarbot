package bot

import (
	"testing"

	"nyxbot-go/internal/commands"
)

func realClient() *Client {
	reg := commands.NewRegistry()
	commands.RegisterAll(reg)
	return &Client{registry: reg}
}

func TestPromptStaysSmallWithRealCatalog(t *testing.T) {
	c := realClient()
	prompt := buildLunarSystemPrompt("Dono", "Ana", false, nil, nil, c.relevantCommandCatalog("chat: grupo", "lunar como faço figurinha?"), "oi")
	t.Logf("prompt: %d bytes", len(prompt))
	if len(prompt) > 22000 {
		t.Fatalf("prompt too large: %d bytes", len(prompt))
	}
}

func TestOrdinaryWordsAreNotInsults(t *testing.T) {
	for _, s := range []string{"escuta essa", "procura pra mim", "cuidado ai"} {
		if !classifyTone(s) {
			t.Errorf("classifyTone(%q) treated as aggressive", s)
		}
	}
	for _, s := range []string{"lunar onde jogo o lixo eletronico?", "aquele filme é um lixo", "lunar minha gata é uma cachorra brava?"} {
		if isInsultingLunar(s) {
			t.Errorf("isInsultingLunar(%q) = true", s)
		}
	}
	for _, s := range []string{"lunar burra", "sua inútil", "lunar você é muito idiota", "vc é um lixo"} {
		if !isInsultingLunar(s) {
			t.Errorf("isInsultingLunar(%q) = false", s)
		}
	}
}

func TestConversationIsNotACommand(t *testing.T) {
	c := realClient()
	for _, s := range []string{
		"lunar o que você acha de beijo no primeiro encontro?",
		"lunar ontem eu dei um abraço na minha mãe e ela chorou muito",
		"lunar aquele filme revela quem matou o cara no final?",
	} {
		if cmd, _, _, ok := c.parseNaturalCommand(s); ok {
			t.Errorf("%q ran .%s", s, cmd)
		}
	}
}
