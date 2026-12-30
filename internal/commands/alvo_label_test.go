package commands

import (
	"testing"

	"go.mau.fi/whatsmeow/types"
)

// Regressão do print: o card do medidor mostrava "@573505331116" (o número
// do LID) em vez do nome, porque usava target.User cru. O rótulo do alvo
// precisa resolver nome de participante/contato antes de cair no número.
func TestTargetLabelUsaNomeNaoNumero(t *testing.T) {
	kaique := types.NewJID("5511999999999", types.DefaultUserServer)
	lid := types.NewJID("100000000000001", types.HiddenUserServer)

	ctx := &Context{
		IsGroup: true,
		GroupInfo: &types.GroupInfo{Participants: []types.GroupParticipant{
			{JID: kaique, LID: lid, DisplayName: "Kaique"},
		}},
		Sender:   kaique,
		PushName: "Kaique",
	}
	if got := targetLabel(ctx, lid); got != "Kaique" {
		t.Errorf("alvo por LID devia resolver pelo participante, got %q", got)
	}
	if got := targetLabel(ctx, kaique); got != "Kaique" {
		t.Errorf("alvo por PN devia resolver pelo participante, got %q", got)
	}

	self := &Context{Sender: kaique, PushName: "Marcos"}
	if got := targetLabel(self, kaique); got != "Marcos" {
		t.Errorf("sem grupo, o próprio remetente usa o PushName, got %q", got)
	}

	empty := &Context{}
	if got := targetLabel(empty, kaique); got != "+5511999999999" {
		t.Errorf("fallback honesto para PN sem nome, got %q", got)
	}
	if got := targetLabel(empty, lid); got != "Membro" {
		t.Errorf("LID sem nome não pode virar número no card, got %q", got)
	}
}
