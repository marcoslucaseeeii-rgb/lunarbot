package commands

import (
	"strings"
	"testing"

	"nyxbot-go/internal/config"
)

// Um apelido não pode liberar para um membro o que o comando original nega.
func TestTojiAliasKeepsTargetPermissions(t *testing.T) {
	reg := NewRegistry()
	RegisterAll(reg)

	member := &Context{Config: &config.Config{}, IsGroup: true, IsBotAdmin: true}
	admin := &Context{Config: &config.Config{}, IsGroup: true, IsBotAdmin: true, IsAdmin: true}
	for _, name := range []string{
		"adverter", "rm_adv", "lista_adv", "ver_adv", "limpar_adv", "desmute", "linkgp", "resetlink",
		"descgp", "nomegp", "listanegra", "tirardalista", "marcar2", "marcarwa", "closegp", "rm_opengp",
		"add_palavra", "rm_palavra", "antipalavra", "simih", "anti_notas", "advlink", "autoresposta",
		"gp", "resetvelha", "msgadm",
	} {
		cmd := reg.Get(name)
		if cmd == nil {
			t.Errorf("comando %q não registrado", name)
			continue
		}
		if ok, _ := reg.CanRun(cmd, member); ok {
			t.Errorf("membro comum não pode usar %q", name)
		}
		if ok, reason := reg.CanRun(cmd, admin); !ok {
			t.Errorf("admin deveria usar %q: %s", name, reason)
		}
	}
}

func TestTojiAliasForwardsAndStubsAreHonest(t *testing.T) {
	sim := newCommandSimulation(t)
	run := func(tc commandSimulationCase) (*Context, *simulationBot) {
		tc.isGroup, tc.isAdmin = true, true
		ctx, bot := sim.newContext(0, tc)
		if err := sim.registry.Get(tc.command).Execute(ctx); err != nil {
			t.Fatalf("%s: %v", tc.command, err)
		}
		return ctx, bot
	}

	ctx, _ := run(commandSimulationCase{command: "add_palavra", query: "banana", args: []string{"banana"}})
	if got := ctx.DB.ListBannedWords(ctx.From.String()); len(got) != 1 || got[0] != "banana" {
		t.Fatalf("palavra não foi salva: %v", got)
	}

	_, bot := run(commandSimulationCase{command: "opengp", query: "06:00", args: []string{"06:00"}})
	if got := bot.visibleText(); !strings.Contains(got, "ainda não está disponível") {
		t.Fatalf("resposta inesperada: %q", got)
	}
}

func TestWarnRemovesAndResetsOnThirdStrike(t *testing.T) {
	sim := newCommandSimulation(t)
	tc := commandSimulationCase{command: "warn", args: []string{"@5511888999003"}, isGroup: true, isAdmin: true, isBotAdmin: true}
	for range 3 {
		ctx, bot := sim.newContext(0, tc)
		if err := sim.registry.Get("warn").Execute(ctx); err != nil {
			t.Fatal(err)
		}
		if len(ctx.DB.ListWarns(ctx.From.String())) == 0 && !bot.hasAction("remove_group_participant") {
			t.Fatal("advertências zeradas sem remover o membro")
		}
	}
	ctx, _ := sim.newContext(0, tc)
	if got := ctx.DB.ListWarns(ctx.From.String()); len(got) != 0 {
		t.Fatalf("advertências deveriam zerar após a remoção: %v", got)
	}
}
