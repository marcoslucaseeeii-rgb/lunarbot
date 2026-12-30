package commands

import (
	"testing"

	"go.mau.fi/whatsmeow/types"
)

// Regressão do print: ".rankgay top 10" gerava só 5 linhas (o argumento era
// ignorado), o filtro do rank gay nunca rodava para o .rankgay (título
// "RANK GAY" != "gay", então Andressa/so-yon entravam na lista) e rótulo só
// de símbolos saía em branco no card.

func TestRankLimitFromQuery(t *testing.T) {
	cases := []struct {
		q    string
		want int
	}{
		{"top 10", 10},
		{"10", 10},
		{"top10", 10},
		{"top 3", 3},
		{"top 99", 10},
		{"top 1", 2},
		{"", 5},
		{"melhor gosto pra música", 5},
		{"festa 2000", 5},
	}
	for _, tc := range cases {
		if got := rankLimitFromQuery(tc.q, 5); got != tc.want {
			t.Errorf("rankLimitFromQuery(%q) = %d, want %d", tc.q, got, tc.want)
		}
	}
}

func TestParticipantLabelIgnoraNomeSoDeSimbolos(t *testing.T) {
	ctx := &Context{}
	pn := types.NewJID("5511999999999", types.DefaultUserServer)
	emojiOnly := types.GroupParticipant{JID: pn, PhoneNumber: pn, DisplayName: "🧊✡🧊"}
	if got := participantLabel(ctx, emojiOnly); got != "+5511999999999" {
		t.Errorf("nome só de símbolos devia cair pro número, got %q", got)
	}
	named := types.GroupParticipant{JID: pn, PhoneNumber: pn, DisplayName: "Kaique"}
	if got := participantLabel(ctx, named); got != "Kaique" {
		t.Errorf("DisplayName normal continua valendo, got %q", got)
	}
}

func TestLooksLikeFemaleNameComSimbolosNasPontas(t *testing.T) {
	cases := []struct {
		name string
		want bool
	}{
		{"Andressa Cruz", true},
		{"☾Andressa Cruz", true},
		{"~Bia🌸", true},
		{"so-yon", true},
		{"Vitor", false},
		{"Sieger", false},
		{"lemoretti", false},
	}
	for _, tc := range cases {
		if got := looksLikeFemaleName(tc.name); got != tc.want {
			t.Errorf("looksLikeFemaleName(%q) = %v, want %v", tc.name, got, tc.want)
		}
	}
}
