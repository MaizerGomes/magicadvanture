package game

import (
	"fmt"
	"strings"
)

func tr(lang, en, pt string) string {
	if NormalizeLanguage(lang) == LanguagePortuguese {
		return pt
	}
	return en
}

// NextStep is the wise man's answer to "what should I do now?".
func NextStep(gs *GameState) string {
	t := func(en, pt string) string { return tr(gs.Language, en, pt) }
	switch {
	case gs.Health*2 < gs.MaxHealth && gs.Gold < 20:
		return t("You are hurt and a potion costs 20 gold. Earn some first: answer the challenge at the Hall of Wisdom, in the Knowledge Hall.", "Estás ferido e uma poção custa 20 de ouro. Ganha algum primeiro: responde ao desafio do Salão da Sabedoria, no Salão do Saber.")
	case gs.Health*2 < gs.MaxHealth:
		return t("You are hurt. Buy a potion in the Shop before fighting.", "Estás ferido. Compra uma poção na Loja antes de lutar.")
	case !gs.HasSteelSword && gs.Gold >= 50:
		return t("You can afford the Steel Sword. Go to the Shop.", "Já podes comprar a Espada de Aço. Vai à Loja.")
	case !gs.HasSunAmulet && !gs.HasWater && gs.Gold < 10:
		return t("You need 10 gold for a Water Skin. Answer the challenge at the Hall of Wisdom to earn some.", "Precisas de 10 de ouro para um Cantil. Responde ao desafio do Salão da Sabedoria para o ganhar.")
	case !gs.HasSunAmulet && !gs.HasWater:
		return t("The desert needs water. Buy a Water Skin in the Shop (10 gold).", "O deserto pede água. Compra um Cantil na Loja (10 de ouro).")
	case !gs.HasSunAmulet:
		return t("Cross the forest to the desert and find the Sphinx.", "Atravessa a floresta até ao deserto e procura a Esfinge.")
	case !gs.HasIceCrystal && !gs.HasFurCoat && gs.Gold < 40:
		return t("You need 40 gold for a Fur Coat. Fight the troll in the river cave, or take on the quizzes.", "Precisas de 40 de ouro para um Casaco de Pele. Luta contra o troll na gruta do rio, ou responde às perguntas.")
	case !gs.HasIceCrystal && !gs.HasFurCoat:
		return t("The Arctic is freezing. Buy a Fur Coat in the Shop (40 gold).", "O Ártico é gelado. Compra um Casaco de Pele na Loja (40 de ouro).")
	case !gs.HasIceCrystal:
		return t("Go north past the river and face the Frost Giant on the cliffs.", "Segue para norte depois do rio e enfrenta o Gigante de Gelo nas falésias.")
	case gs.Level < 4:
		return t("You have both treasures. Reach level 4 before facing the Dragon.", "Já tens os dois tesouros. Chega ao nível 4 antes de enfrentar o Dragão.")
	default:
		return t("You are ready. From the desert, climb the mountain and face the Dragon!", "Estás pronto. A partir do deserto, sobe a montanha e enfrenta o Dragão!")
	}
}

// Journal lists what has been done and what is left.
func Journal(gs *GameState) string {
	t := func(en, pt string) string { return tr(gs.Language, en, pt) }
	var b strings.Builder
	section := func(title string, entries []struct {
		done   bool
		en, pt string
	}) {
		fmt.Fprintf(&b, "\n%s\n", title)
		for _, e := range entries {
			mark := "[ ]"
			if e.done {
				mark = "[x]"
			}
			fmt.Fprintf(&b, "  %s %s\n", mark, t(e.en, e.pt))
		}
	}
	type entry = struct {
		done   bool
		en, pt string
	}
	section(t("Main quest", "Missão principal"), []entry{
		{gs.HasSunAmulet, "Win the Sun Amulet", "Conquistar o Amuleto do Sol"},
		{gs.HasIceCrystal, "Win the Ice Crystal", "Conquistar o Cristal de Gelo"},
		{gs.Level >= 4, "Reach level 4", "Chegar ao nível 4"},
		{gs.HasWon(), "Slay the Dragon", "Derrotar o Dragão"},
	})
	section(t("Side quests", "Missões secundárias"), []entry{
		{gs.IsTrollDead, "Defeat the Troll", "Vencer o Troll"},
		{gs.IsBeastDead, "Calm or defeat the Beast", "Acalmar ou vencer a Fera"},
		{gs.HasMoonPearl || gs.HasSageBlessing, "Recover the Moon Pearl", "Recuperar a Pérola da Lua"},
		{gs.HasSageBlessing, "Earn the Sage's Blessing", "Receber a Bênção do Sábio"},
		{gs.HasTriptychBlessing, "Offer the Three Signs", "Oferecer os Três Sinais"},
		{gs.Is1x1x1x1Dead, "Defeat the glitch", "Derrotar a falha"},
	})
	return b.String()
}

// WorldMap draws the places and marks where the player is.
func WorldMap(gs *GameState) string {
	at := func(id, en, pt string) string {
		name := tr(gs.Language, en, pt)
		if gs.CurrentRoomID == id {
			return "*" + name + "*"
		}
		return name
	}
	return fmt.Sprintf(`
%s
 +-- %s, %s, %s, %s
 +-- %s
      +-- %s, %s
      +-- %s
      |    +-- %s
      |    +-- %s --- %s
      +-- %s
           +-- %s
           +-- %s: %s, %s, %s
           +-- %s: %s
                        %s --- %s --- %s

* = %s
`,
		at("village", "Village", "Aldeia"),
		at("shop", "Shop", "Loja"), at("garden", "Zen Garden", "Jardim Zen"), at("sage_hut", "Wise Man", "Sábio"), at("knowledge_hall", "Knowledge Hall", "Salão do Saber"),
		at("forest", "Forest", "Floresta"), at("zoo", "Zoo", "Zoo"), at("old_ruins", "Ruins", "Ruínas"),
		at("desert", "Desert", "Deserto"), at("sphinx", "Sphinx", "Esfinge"), at("mountain", "Mountain", "Montanha"), at("observatory", "Observatory", "Observatório"),
		at("river", "River", "Rio"), at("cave", "Cave", "Gruta"),
		at("harbor", "Harbour", "Porto"), at("lighthouse", "Lighthouse", "Farol"), at("tide_caves", "Tide Caves", "Grutas da Maré"), at("moonwell", "Moonwell", "Poço da Lua"),
		at("arctic", "Arctic", "Ártico"), at("frost_cliffs", "Frost Cliffs", "Falésias Geladas"),
		at("ice_bridge", "Ice Bridge", "Ponte de Gelo"), at("void", "Void", "Vazio"), at("binary_sea", "Binary Sea", "Mar Binário"),
		tr(gs.Language, "you are here", "estás aqui"))
}

// TranslateRoomName turns a room id into a short name for lists.
func TranslateRoomName(lang, id string) string {
	name := strings.ReplaceAll(id, "_", " ")
	pt := map[string]string{"village": "aldeia", "forest": "floresta", "river": "rio", "harbor": "porto", "desert": "deserto", "arctic": "ártico", "mountain": "montanha", "shop": "loja", "garden": "jardim", "cave": "gruta"}
	if v, ok := pt[id]; ok && NormalizeLanguage(lang) == LanguagePortuguese {
		return v
	}
	return name
}
