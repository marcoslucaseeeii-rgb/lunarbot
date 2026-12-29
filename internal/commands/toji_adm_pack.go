package commands

import (
	"fmt"
	"slices"
	"strings"
)

func registerTojiAdmPack(r *Registry) {
	// Override menuadm with the full Toji-style Admin Menu
	r.Register(&Command{
		Name:        "menuadm",
		Category:    "admin",
		Description: "Exibe o menu completo de Administração, Configurações e Ativações do grupo",
		Execute: func(ctx *Context) error {
			menu := `┏╾ׁ═╼°❀•°: | ⊱🌸⊰ | :°•❀°╾ᷓ═╼┓
┣⋆⃟ۣۜ᭪➣ 𖡦 𝐀𝐃𝐌𝐒 【⛩️】
┗╾ׁ═╼°❀•°: | ⊱🌸⊰ | :°•❀°╾ᷓ═╼┛
╎
┏╾ׁ═╼°❀•°: | ⊱🌸⊰ | :°•❀°╾ᷓ═╼┓
┃╭━━─ ≪ •❈• ≫ ─━━╮
┃╎☆ۣۜۜ͜͡🎴 !Ban "@"
┃╎☆ۣۜۜ͜͡🎴 !MuteB
┃╎☆ۣۜۜ͜͡🎴 !AddCmdAdm
┃╎☆ۣۜۜ͜͡🎴 !DelCmdAdm
┃╎☆ۣۜۜ͜͡🎴 !ListaCmdAdm
┃╎☆ۣۜۜ͜͡🎴 !Adverter "@pessoa"
┃╎☆ۣۜۜ͜͡🎴 !Rm_adv "@pessoa"
┃╎☆ۣۜۜ͜͡🎴 !Lista_adv "advertências"
┃╎☆ۣۜۜ͜͡🎴 !Ver_adv "@pessoa"
┃╎☆ۣۜۜ͜͡🎴 !Limpar_Adv
┃╎☆ۣۜۜ͜͡🎴 !Aceitar "Solicitações"
┃╎☆ۣۜۜ͜͡🎴 !Ausente "texto de ausência"
┃╎☆ۣۜۜ͜͡🎴 !Ativo "volta da ausência"
┃╎☆ۣۜۜ͜͡🎴 !Anotar "texto"
┃╎☆ۣۜۜ͜͡🎴 !Anotações
┃╎☆ۣۜۜ͜͡🎴 !rmnota "nota"
┃╎☆ۣۜۜ͜͡🎴 !Banghost (❗)
┃╎☆ۣۜۜ͜͡🎴 !mute "@pessoa"
┃╎☆ۣۜۜ͜͡🎴 !desmute "@pessoa"
┃╎☆ۣۜۜ͜͡🎴 !Prefixos
┃╎☆ۣۜۜ͜͡🎴 !Add_palavra "palavrão"
┃╎☆ۣۜۜ͜͡🎴 !Rm_palavra "palavrão"
┃╎☆ۣۜۜ͜͡🎴 !Rg_aviso
┃╎☆ۣۜۜ͜͡🎴 !Rm_aviso
┃╎☆ۣۜۜ͜͡🎴 !ListaNegra "55xxxx"
┃╎☆ۣۜۜ͜͡🎴 !TirarDaLista "55xxxx"
┃╎☆ۣۜۜ͜͡🎴 !ListaBranca <@ / list>
┃╎☆ۣۜۜ͜͡🎴 !RmListaBranca <@>
┃╎☆ۣۜۜ͜͡🎴 !Listafake
┃╎☆ۣۜۜ͜͡🎴 !Listaban
┃╎☆ۣۜۜ͜͡🎴 !Revelar "viewOnce"
┃╎☆ۣۜۜ͜͡🎴 !Promover "@"
┃╎☆ۣۜۜ͜͡🎴 !Rebaixar "@"
┃╎☆ۣۜۜ͜͡🎴 !sh_num "5521"
┃╎☆ۣۜۜ͜͡🎴 !Linkgp
┃╎☆ۣۜۜ͜͡🎴 !Sorteio
┃╎☆ۣۜۜ͜͡🎴 !Sorteio2
┃╎☆ۣۜۜ͜͡🎴 !Sortear
┃╎☆ۣۜۜ͜͡🎴 !Totag "mensagem"
┃╎☆ۣۜۜ͜͡🎴 !Hidetag "texto"
┃╎☆ۣۜۜ͜͡🎴 !Marcar "marca membros"
┃╎☆ۣۜۜ͜͡🎴 !Marcar2
┃╎☆ۣۜۜ͜͡🎴 !MarcarWa
┃╎☆ۣۜۜ͜͡🎴 !Atividades
┃╎☆ۣۜۜ͜͡🎴 !MsgAdm "texto"
┃╎☆ۣۜۜ͜͡🎴 !Sorteiogold
┃╎☆ۣۜۜ͜͡🎴 !Resetvelha
┃╎☆ۣۜۜ͜͡🎴 !Regras
┃╎☆ۣۜۜ͜͡🎴 !Papof
┃╎☆ۣۜۜ͜͡🎴 !Rv_forca
┃╎☆ۣۜۜ͜͡🎴 !Revelar_anagrama
┃╎☆ۣۜۜ͜͡🎴 !Revelar_gartic
┃╎☆ۣۜۜ͜͡🎴 !Revelar_enigma
┃╎☆ۣۜۜ͜͡🎴 !Banfake (❗)
┃╎☆ۣۜۜ͜͡🎴 !Addcmdgold
┃╎☆ۣۜۜ͜͡🎴 !Delcmdgold
┃╰━━─ ≪ •❈• ≫ ─━━╯
┗╾ׁ═╼°❀•°: | ⊱🌸⊰ | :°•❀°╾ᷓ═╼┛
╎
┏╾ׁ═╼°❀•°: | ⊱🌸⊰ | :°•❀°╾ᷓ═╼┓
┣⋆⃟ۣۜ᭪➣ 𖡦 𝐂𝐎𝐍𝐅𝐈𝐆𝐔𝐑𝐀𝐑 【🍸】
┗╾ׁ═╼°❀•°: | ⊱🌸⊰ | :°•❀°╾ᷓ═╼┛
╎
┏╾ׁ═╼°❀•°: | ⊱🌸⊰ | :°•❀°╾ᷓ═╼┓
┃╭━━─ ≪ •❈• ≫ ─━━╮
┃╎ঔৣ͜͡💧 !Gp a/f
┃╎ঔৣ͜͡💧 !ChannelGp
┃╎ঔৣ͜͡💧 !Fundo_BemVindo
┃╎ঔৣ͜͡💧 !Fundo_Saiu
┃╎ঔৣ͜͡💧 !TempoCmd segundos
┃╎ঔৣ͜͡💧 !Opengp "06:00"
┃╎ঔৣ͜͡💧 !Closegp "22:00"
┃╎ঔৣ͜͡💧 !Time-status
┃╎ঔৣ͜͡💧 !Rm_opengp
┃╎ঔৣ͜͡💧 !Bemvindo
┃╎ঔৣ͜͡💧 !Bemvindo2
┃╎ঔৣ͜͡💧 !infobv
┃╎ঔৣ͜͡💧 !Criartabela
┃╎ঔৣ͜͡💧 !info_adverter
┃╎ঔৣ͜͡💧 !info_listanegra
┃╎ঔৣ͜͡💧 !infocontador
┃╎ঔৣ͜͡💧 !Descgp "texto"
┃╎ঔৣ͜͡💧 !Fotogp "marcar image"
┃╎ঔৣ͜͡💧 !Gpinfo
┃╎ঔৣ͜͡💧 !Nomegp "name"
┃╎ঔৣ͜͡💧 !Legenda_listanegra "texto"
┃╎ঔৣ͜͡💧 !Legenda_video "texto"
┃╎ঔৣ͜͡💧 !Legenda_estrangeiro "texto"
┃╎ঔৣ͜͡💧 !Legenda_documento "texto"
┃╎ঔৣ͜͡💧 !Legendabv "texto"
┃╎ঔৣ͜͡💧 !Legendasaiu "texto"
┃╎ঔৣ͜͡💧 !Legendabv2 "texto"
┃╎ঔৣ͜͡💧 !Legendasaiu2 "texto"
┃╎ঔৣ͜͡💧 !resetlink (❗)
┃╰━━─ ≪ •❈• ≫ ─━━╯
┗╾ׁ═╼°❀•°: | ⊱🌸⊰ | :°•❀°╾ᷓ═╼┛
╎
┏╾ׁ═╼°❀•°: | ⊱🌸⊰ | :°•❀°╾ᷓ═╼┓
┣⋆⃟ۣۜ᭪➣ 𖡦 𝗔𝗧𝗜𝗩𝗔𝗖̧𝗢̃𝗘𝗦 【🔥】
┗╾ׁ═╼°❀•°: | ⊱🌸⊰ | :°•❀°╾ᷓ═╼┛
╎
┏╾ׁ═╼°❀•°: | ⊱🌸⊰ | :°•❀°╾ᷓ═╼┓
┃╭━━─ ≪ •❈• ≫ ─━━╮
┃╎ঔৣ͜͡🀄 !Status
┃╎ঔৣ͜͡🀄 !AntiPay
┃╎ঔৣ͜͡🀄 !Noprefix
┃╎ঔৣ͜͡🀄 !Autodl "auto baixar"
┃╎ঔৣ͜͡🀄 !Antilink
┃╎ঔৣ͜͡🀄 !Advlink
┃╎ঔৣ͜͡🀄 !AntiBots
┃╎ঔৣ͜͡🀄 !AntiMarcar
┃╎ঔৣ͜͡🀄 !Antilinkgp
┃╎ঔৣ͜͡🀄 !Advlinkgp
┃╎ঔৣ͜͡🀄 !Advflood
┃╎ঔৣ͜͡🀄 !Autosticker
┃╎ঔৣ͜͡🀄 !Antifake
┃╎ঔৣ͜͡🀄 !Anti_notas
┃╎ঔৣ͜͡🀄 !Anticontato
┃╎ঔৣ͜͡🀄 !Antiloc
┃╎ঔৣ͜͡🀄 !LimitCmd
┃╎ঔৣ͜͡🀄 !Antipalavra
┃╎ঔৣ͜͡🀄 !So_adm
┃╎ঔৣ͜͡🀄 !Antiimg
┃╎ঔৣ͜͡🀄 !Antivideo
┃╎ঔৣ͜͡🀄 !Antiaudio
┃╎ঔৣ͜͡🀄 !Antidoc
┃╎ঔৣ͜͡🀄 !Antisticker
┃╎ঔৣ͜͡🀄 !Anticatalogo
┃╎ঔৣ͜͡🀄 !Multiprefix
┃╎ঔৣ͜͡🀄 !Autoban
┃╎ঔৣ͜͡🀄 !Anagrama
┃╎ঔৣ͜͡🀄 !X9viewonce
┃╎ঔৣ͜͡🀄 !Limitexto
┃╎ঔৣ͜͡🀄 !X9adm
┃╎ঔৣ͜͡🀄 !Simih
┃╎ঔৣ͜͡🀄 !Simih2
┃╎ঔৣ͜͡🀄 !ModoRPG
┃╎ঔৣ͜͡🀄 !Modogamer
┃╎ঔৣ͜͡🀄 !Autoresposta
┃╎ঔৣ͜͡🀄 !+18
┃╰━━─ ≪ •❈• ≫ ─━━╯
┗╾ׁ═╼°❀•°: | ⊱🌸⊰ | :°•❀°╾ᷓ═╼┛

💡 _Use *!infocmd <comando>* para saber exatamente o que cada função faz._`
			return ctx.Reply(menu)
		},
	})

	regIfMissing := func(cmd *Command) {
		if r.Get(cmd.Name) == nil {
			r.Register(cmd)
		}
	}

	// aliasCmd encaminha para um comando existente, opcionalmente com
	// argumentos fixos. O registro confere as permissões do alias, não as do
	// destino, então o alias precisa copiá-las.
	aliasCmd := func(name, target, desc string, fixed ...string) {
		t := r.Get(target)
		if t == nil {
			return
		}
		regIfMissing(&Command{
			Name: name, Category: "admin", Description: desc,
			Admin: t.Admin, Dono: t.Dono, OnlyGroup: t.OnlyGroup, OnlyPv: t.OnlyPv, NeedBotAdmin: t.NeedBotAdmin,
			Execute: func(ctx *Context) error {
				if len(fixed) == 0 {
					return t.Execute(ctx)
				}
				forwarded := *ctx
				forwarded.Args = append(slices.Clone(fixed), ctx.Args...)
				forwarded.Q = strings.TrimSpace(strings.Join(fixed, " ") + " " + ctx.Q)
				return t.Execute(&forwarded)
			},
		})
	}

	// notAvailable mantém o nome conhecido sem fingir que algo foi feito.
	notAvailable := func(name, desc, hint string) {
		regIfMissing(&Command{
			Name: name, Category: "admin", Description: desc + " (ainda não disponível)",
			Execute: func(ctx *Context) error {
				msg := fmt.Sprintf("🚧 *%s%s* ainda não está disponível. Nada foi alterado.", ctx.Prefix, name)
				if hint != "" {
					msg += "\n" + strings.ReplaceAll(hint, "{p}", ctx.Prefix)
				}
				return ctx.Reply(msg)
			},
		})
	}

	// Alias existing Lunar Bot admin commands
	aliasCmd("adverter", "advertir", "Aplica uma advertência formal a um membro (@pessoa ou respondendo a mensagem).")
	aliasCmd("rm_adv", "unwarn", "Remove uma advertência de um membro.")
	aliasCmd("lista_adv", "listwarn", "Lista todos os membros advertidos no grupo.")
	aliasCmd("ver_adv", "listwarn", "Mostra quantas advertências cada membro possui.")
	aliasCmd("desmute", "unmute", "Remove o silenciamento (mute) de um membro no grupo.")
	aliasCmd("revelar", "revela", "Revela mídia de visualização única (ViewOnce) marcada.")
	aliasCmd("linkgp", "link", "Obtém e envia o link de convite atual do grupo.")
	aliasCmd("resetlink", "revogar", "Revoga o link atual do grupo e gera um novo.")
	aliasCmd("descgp", "setdesc", "Altera a descrição do grupo.")
	aliasCmd("nomegp", "setnomegrupo", "Altera o nome do grupo.")
	aliasCmd("gpinfo", "grupo", "Mostra informações detalhadas do grupo atual.")
	aliasCmd("listanegra", "blacklist", "Adiciona um número à lista negra do grupo para banimento automático.", "add")
	aliasCmd("tirardalista", "unban", "Remove um número da lista negra do grupo.")
	aliasCmd("marcar2", "marcar", "Marca todos os membros do grupo em formato de lista.")
	aliasCmd("marcarwa", "marcar", "Marca todos os membros do grupo.")
	aliasCmd("closegp", "agendafechar", "Agenda o horário de fechamento automático do grupo (ex: 22:00).")
	aliasCmd("rm_opengp", "agendafechar_cancelar", "Remove o agendamento de fechamento automático do grupo.")
	aliasCmd("add_palavra", "palavrao", "Adiciona uma palavra proibida ao filtro do grupo.", "add")
	aliasCmd("rm_palavra", "palavrao", "Remove uma palavra do filtro do grupo.", "del")
	aliasCmd("antipalavra", "palavrao", "Gerencia o filtro de palavras proibidas do grupo.")
	aliasCmd("simih", "simi", "Ativa ou desativa o Simi no grupo.")
	aliasCmd("simih2", "simi", "Ativa ou desativa o Simi no grupo.")
	aliasCmd("anti_notas", "antiaudio", "Bloqueia mensagens de áudio/notas de voz no grupo.")
	aliasCmd("advlink", "antilinkhard", "Apaga links e aplica advertência a quem enviou.")
	aliasCmd("autoresposta", "autoreply", "Gerencia respostas automáticas por palavras-chave.")

	regIfMissing(&Command{
		Name: "gp", Category: "admin", Admin: true, NeedBotAdmin: true, OnlyGroup: true,
		Description: "Abre ou fecha o grupo (use: !gp a ou !gp f).",
		Execute: func(ctx *Context) error {
			target := ""
			switch strings.ToLower(strings.TrimSpace(ctx.Q)) {
			case "a", "abrir":
				target = "abrir"
			case "f", "fechar":
				target = "fechar"
			}
			if t := ctx.Registry.Get(target); t != nil {
				return t.Execute(ctx)
			}
			return ctx.Reply(fmt.Sprintf("❗ Use *%sgp a* para abrir ou *%sgp f* para fechar.", ctx.Prefix, ctx.Prefix))
		},
	})

	regIfMissing(&Command{
		Name: "limpar_adv", Category: "admin", Admin: true, OnlyGroup: true,
		Description: "Zera todas as advertências registradas no grupo.",
		Execute: func(ctx *Context) error {
			if err := ctx.DB.ClearWarns(ctx.From.String(), ""); err != nil {
				return ctx.Reply("❌ Não consegui zerar as advertências: " + err.Error())
			}
			return ctx.Reply("✅ Todas as advertências do grupo foram zeradas.")
		},
	})

	regIfMissing(&Command{
		Name: "resetvelha", Category: "admin", Admin: true, OnlyGroup: true,
		Description: "Reseta a partida atual de Jogo da Velha no grupo.",
		Execute: func(ctx *Context) error {
			gameMu.Lock()
			_, active := velhaGames[ctx.From.String()]
			delete(velhaGames, ctx.From.String())
			gameMu.Unlock()
			if !active {
				return ctx.Reply("Não há partida de Jogo da Velha ativa.")
			}
			return ctx.Reply("♻️ Partida de Jogo da Velha encerrada.")
		},
	})

	// Admin utilities & info
	regIfMissing(&Command{
		Name: "msgadm", Category: "admin", Admin: true, OnlyGroup: true,
		Description: "Envia um comunicado oficial da administração.",
		Execute: func(ctx *Context) error {
			if ctx.Q == "" {
				return ctx.Reply("📌 Uso: `!MsgAdm seu comunicado`")
			}
			return ctx.Reply("📣 *COMUNICADO DA ADMINISTRAÇÃO*\n\n" + ctx.Q)
		},
	})
	regIfMissing(&Command{
		Name: "sortear", Category: "admin",
		Description: "Sorteia um item da lista informada.",
		Execute: func(ctx *Context) error {
			var options []string
			for _, part := range strings.Split(ctx.Q, ",") {
				if part = strings.TrimSpace(part); part != "" {
					options = append(options, part)
				}
			}
			if len(options) == 0 {
				return ctx.Reply("📌 Uso: `!Sortear opção1, opção2, opção3`")
			}
			return ctx.Reply("🎲 Resultado do sorteio: *" + options[randInt(0, len(options)-1)] + "*")
		},
	})
	for _, info := range []struct{ name, desc, msg string }{
		{"listacmdadm", "Lista os comandos exclusivos de administradores do grupo.", "📋 Use `{p}menuadm` para visualizar os comandos administrativos."},
		{"prefixos", "Mostra o prefixo reconhecido pelo bot.", "🔣 Prefixo ativo aqui: `{p}`"},
		{"regras", "Exibe as regras do grupo.", "📜 Consulte a descrição do grupo para ver as regras oficiais."},
		{"info_adverter", "Explica como funciona o sistema de advertências.", "⚠️ *Sistema de Advertências*\nUse `{p}adverter @pessoa`. Na 3ª advertência o membro é removido, se o bot for admin."},
	} {
		msg := info.msg
		regIfMissing(&Command{
			Name: info.name, Category: "admin", Description: info.desc,
			Execute: func(ctx *Context) error { return ctx.Reply(strings.ReplaceAll(msg, "{p}", ctx.Prefix)) },
		})
	}

	// Itens do menu Toji que o bot ainda não implementa.
	for _, c := range []struct{ name, desc, hint string }{
		{"muteb", "Silencia o bot no grupo.", ""},
		{"addcmdadm", "Adiciona um comando exclusivo para administradores.", ""},
		{"delcmdadm", "Remove um comando de administradores.", ""},
		{"ausente", "Define uma mensagem de ausência.", "Use *{p}afk <motivo>*."},
		{"ativo", "Remove seu status de ausência.", "O *{p}afk* termina sozinho quando você manda uma mensagem."},
		{"anotar", "Salva uma anotação no mural do grupo.", ""},
		{"anotacoes", "Exibe as anotações do grupo.", ""},
		{"rmnota", "Remove uma anotação do mural.", ""},
		{"banghost", "Remove membros inativos.", "Use *{p}inativos* para ver quem está inativo."},
		{"rg_aviso", "Registra um aviso fixo.", ""},
		{"rm_aviso", "Remove o aviso fixo.", ""},
		{"listabranca", "Lista branca de membros.", ""},
		{"rmlistabranca", "Remove da lista branca.", ""},
		{"listafake", "Lista números estrangeiros do grupo.", ""},
		{"listaban", "Lista banidos recentemente.", "A lista negra está em *{p}blacklist*."},
		{"sh_num", "Busca membros pelo DDD.", ""},
		{"sorteio2", "Sorteio alternativo.", "Use *{p}sortear opção1, opção2*."},
		{"sorteiogold", "Sorteio valendo moedas.", ""},
		{"atividades", "Resumo de atividades do grupo.", "Use *{p}rank*."},
		{"papof", "Modo off-topic.", ""},
		{"rv_forca", "Revela a palavra da Forca.", ""},
		{"revelar_anagrama", "Revela o anagrama.", ""},
		{"revelar_gartic", "Revela a resposta do Gartic.", ""},
		{"revelar_enigma", "Revela o enigma.", ""},
		{"banfake", "Bane números estrangeiros.", "O *{p}antifake* barra a entrada deles."},
		{"addcmdgold", "Adiciona um comando pago.", ""},
		{"delcmdgold", "Remove um comando pago.", ""},
		{"channelgp", "Vincula um canal ao grupo.", ""},
		{"fotogp", "Altera a foto do grupo.", ""},
		{"fundo_bemvindo", "Fundo do card de boas-vindas.", ""},
		{"fundo_saiu", "Fundo do card de despedida.", ""},
		{"tempocmd", "Cooldown entre comandos.", ""},
		{"opengp", "Abertura automática do grupo.", "Para agendar o fechamento use *{p}closegp HH:MM*."},
		{"time-status", "Mostra os horários agendados.", ""},
		{"bemvindo2", "Segundo estilo de boas-vindas.", "Use *{p}bemvindo*."},
		{"criartabela", "Tabela de regras do grupo.", ""},
		{"legenda_listanegra", "Mensagem da lista negra.", ""},
		{"legenda_video", "Legenda padrão de vídeos.", ""},
		{"legenda_estrangeiro", "Mensagem para número estrangeiro.", ""},
		{"legenda_documento", "Legenda padrão de documentos.", ""},
		{"legendabv", "Texto de boas-vindas.", ""},
		{"legendasaiu", "Texto de despedida.", ""},
		{"legendabv2", "Texto de boas-vindas 2.", ""},
		{"legendasaiu2", "Texto de despedida 2.", ""},
		{"antipay", "Bloqueia mensagens de pagamento.", ""},
		{"autodl", "Baixa links de mídia automaticamente.", "Use *{p}tiktok*, *{p}instagram* ou *{p}play*."},
		{"antibots", "Remove outros bots.", ""},
		{"antimarcar", "Impede marcações em massa.", "O *{p}antitodos* barra o @todos."},
		{"advlinkgp", "Adverte links de outros grupos.", "O *{p}antilinkgp* apaga esses links."},
		{"advflood", "Adverte flood.", "O *{p}antiflood* silencia quem faz flood."},
		{"autosticker", "Figurinhas automáticas.", "Use *{p}s* respondendo a mídia."},
		{"limitcmd", "Limite de comandos por minuto.", ""},
		{"so_adm", "Bot só para administradores.", ""},
		{"multiprefix", "Vários prefixos.", ""},
		{"autoban", "Ban automático por advertências.", "Na 3ª advertência o membro já é removido."},
		{"limitexto", "Bloqueia textões.", ""},
		{"x9adm", "Avisa promoções e rebaixamentos.", ""},
		{"x9viewonce", "Reenvia visualização única.", "Use *{p}revela* respondendo a mídia."},
		{"modorpg", "Liga/desliga o RPG.", ""},
		{"modogamer", "Liga/desliga os jogos.", ""},
		{"+18", "Comandos adultos.", ""},
	} {
		notAvailable(c.name, c.desc, c.hint)
	}
}
