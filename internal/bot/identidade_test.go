package bot

import (
	"strings"
	"testing"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"

	"nyxbot-go/internal/db"
)

// Regressão do print "ela não sabe identificar as pessoas": a IA recebia o
// trecho citado SEM o autor, o papo entre membros nem entrava no histórico
// e um arquivo de música era tratado como voz de quem enviou ("que voz
// bonita, papai!"). Estes testes travam os três rótulos: autor da citação,
// tipo do anexo e autoria de cada fala observada no grupo.

func TestComposePromptBodyComAutorDaCitacao(t *testing.T) {
	byKaique := composePromptBodyForQuoted("azideia", "What did they do to you, bro?", "Kaique", false)
	if !strings.Contains(byKaique, "mensagem de Kaique") || !strings.Contains(byKaique, "azideia") {
		t.Fatalf("citação precisa vir rotulada com o autor Kaique: %q", byKaique)
	}
	// Citação da própria Lunar mantém o aviso de não repetir (comportamento antigo).
	byBot := composePromptBodyForQuoted("oi", "linha velha da lunar", "Lunar", true)
	if !strings.Contains(byBot, "mensagem antiga da Lunar") || !strings.Contains(byBot, "NÃO repita") {
		t.Fatalf("citação da Lunar precisa manter o aviso: %q", byBot)
	}
	// Sem autor resolvido, cai no marcador genérico anterior.
	anon := composePromptBodyForQuoted("oi", "texto citado", "", false)
	if !strings.Contains(anon, "respondendo à mensagem:") {
		t.Fatalf("sem autor, marcador genérico esperado: %q", anon)
	}
}

func TestAttachmentDescriptionDistingueVozDeMusica(t *testing.T) {
	music := &waE2E.Message{AudioMessage: &waE2E.AudioMessage{
		PTT:     proto.Bool(false),
		Seconds: proto.Uint32(133),
	}}
	if got := attachmentDescription(music); !strings.Contains(got, "arquivo de áudio/música de 2:13") {
		t.Fatalf("arquivo de música precisa ser descrito como arquivo, não como voz do remetente: %q", got)
	}
	voice := &waE2E.Message{AudioMessage: &waE2E.AudioMessage{
		PTT:     proto.Bool(true),
		Seconds: proto.Uint32(5),
	}}
	if got := attachmentDescription(voice); got != "mensagem de voz de 0:05" {
		t.Fatalf("mensagem de voz: %q", got)
	}
}

func TestExtractQuotedContextDeAudioCitado(t *testing.T) {
	evt := &events.Message{Message: &waE2E.Message{
		AudioMessage: &waE2E.AudioMessage{
			ContextInfo: &waE2E.ContextInfo{
				QuotedMessage: &waE2E.Message{AudioMessage: &waE2E.AudioMessage{
					PTT:     proto.Bool(false),
					Seconds: proto.Uint32(238),
				}},
			},
		},
	}}
	if got := extractQuotedContext(evt); !strings.Contains(got, "arquivo de áudio/música de 3:58") {
		t.Fatalf("áudio citado sem legenda precisa virar descrição do anexo: %q", got)
	}
}

func TestDisplayNameResolvePorParticipante(t *testing.T) {
	c := &Client{}
	pn := types.NewJID("5511999999999", types.DefaultUserServer)
	lid := types.NewJID("100000000000001", types.HiddenUserServer)
	parts := []types.GroupParticipant{{JID: pn, LID: lid, DisplayName: "Kaique"}}
	if got := c.displayNameForJID(lid, parts); got != "Kaique" {
		t.Fatalf("LID do Kaique devia resolver pelo participante, got %q", got)
	}
	if got := c.displayNameForJID(pn, parts); got != "Kaique" {
		t.Fatalf("PN do Kaique devia resolver pelo participante, got %q", got)
	}
	if got := cleanDisplayName("5511999999999"); got != "" {
		t.Fatalf("nome puramente numérico é ID de transporte e deve ser rejeitado, got %q", got)
	}
}

func TestResolveMentionsForPromptUsaNome(t *testing.T) {
	c := &Client{}
	pn := types.NewJID("5511999999999", types.DefaultUserServer)
	parts := []types.GroupParticipant{{JID: pn, DisplayName: "Kaique"}}
	ci := &waE2E.ContextInfo{MentionedJID: []string{pn.String()}}
	got := c.resolveMentionsForPrompt("@5511999999999 vem ver isso", parts, ci)
	if got != "@Kaique vem ver isso" {
		t.Fatalf("menção devia virar @Nome no prompt, got %q", got)
	}
}

// testMsgInfo monta o MessageInfo via campos promovidos: nesta versão do
// whatsmeow Chat/Sender vivem no MessageSource embutido e não podem ir no
// literal da struct.
func testMsgInfo(chat, sender types.JID, pushName string) types.MessageInfo {
	info := types.MessageInfo{}
	info.Chat = chat
	info.Sender = sender
	info.PushName = pushName
	return info
}

func TestObserveGroupMessageRotulaAutores(t *testing.T) {
	database, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer database.Close()
	c := &Client{db: database}

	chat := types.NewJID("120363000000000000", types.GroupServer)
	marcos := types.NewJID("5522999999999", types.DefaultUserServer)
	kaique := types.NewJID("5511999999999", types.DefaultUserServer)
	parts := []types.GroupParticipant{
		{JID: marcos, DisplayName: "Marcos Irmão"},
		{JID: kaique, DisplayName: "Kaique"},
	}

	plain := &events.Message{
		Info:    testMsgInfo(chat, kaique, "Kaique"),
		Message: &waE2E.Message{Conversation: proto.String("Bora jogarrrrr")},
	}
	if !c.observeGroupMessage(plain, parts, false) {
		t.Fatal("mensagem de membro sem chamar a Lunar devia ser observada")
	}

	quoting := &events.Message{
		Info: testMsgInfo(chat, marcos, "Marcos Irmão"),
		Message: &waE2E.Message{ExtendedTextMessage: &waE2E.ExtendedTextMessage{
			Text: proto.String("azideia"),
			ContextInfo: &waE2E.ContextInfo{
				Participant:   proto.String(kaique.String()),
				QuotedMessage: &waE2E.Message{Conversation: proto.String("What did they do to you, bro?")},
			},
		}},
	}
	if !c.observeGroupMessage(quoting, parts, false) {
		t.Fatal("resposta citando outro membro devia ser observada")
	}

	triggered := &events.Message{
		Info:    testMsgInfo(chat, kaique, "Kaique"),
		Message: &waE2E.Message{Conversation: proto.String("@Lunar oi")},
	}
	if c.observeGroupMessage(triggered, parts, false) {
		t.Fatal("mensagem que chama a Lunar não deve ser observada (o fluxo dela já guarda)")
	}

	hist := database.GetLunarHistory(chat.String(), 10)
	if len(hist) != 2 {
		t.Fatalf("esperava 2 falas observadas no histórico, got %d: %+v", len(hist), hist)
	}
	if !strings.Contains(hist[0].Content, "[Kaique]:") || !strings.Contains(hist[0].Content, "Bora jogar") {
		t.Fatalf("primeira fala precisa do rótulo do autor: %q", hist[0].Content)
	}
	if !strings.Contains(hist[1].Content, "[Marcos Irmão]:") ||
		!strings.Contains(hist[1].Content, "mensagem de Kaique") ||
		!strings.Contains(hist[1].Content, "azideia") {
		t.Fatalf("segunda fala precisa rotular autor atual E autor da citação: %q", hist[1].Content)
	}
}
