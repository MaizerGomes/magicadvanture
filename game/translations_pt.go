package game

// European Portuguese for the menus a player can reach. These win over the older entries.
func init() {
	for en, pt := range map[string]string{
		"A Shadow": "Uma Sombra", "Align the Star Map": "Alinhar o Mapa das Estrelas", "Attack Giant": "Atacar o Gigante",
		"Attack the Beast": "Atacar a Fera", "Back to Knowledge Hall": "Voltar ao Salão do Saber", "Back to Village": "Voltar à Aldeia",
		"Cave": "Gruta", "Climb down to the Desert": "Descer para o Deserto", "Challenge the Figure": "Desafiar a Figura", "Climb the Lighthouse": "Subir ao Farol",
		"Climb the beacon stairs": "Subir as escadas do farol", "Climb to the Observatory": "Subir ao Observatório",
		"Draw Moonlight Water": "Tirar Água do Luar", "East (Harbor)": "Este (Porto)", "East (Ice Bridge)": "Este (Ponte de Gelo)",
		"Enter Glitched Portal": "Entrar no Portal com Falhas", "Enter Hall of Wisdom (Challenge)": "Entrar no Salão da Sabedoria (Desafio)",
		"Enter Shop": "Entrar na Loja", "Enter the Tide Caves": "Entrar nas Grutas da Maré", "Explore the flickering void": "Explorar o vazio",
		"Feed Meat": "Dar Carne", "Fight Frost Giant": "Lutar contra o Gigante de Gelo", "Find the Moonwell": "Procurar o Poço da Lua",
		"Fur Coat (40g) - Required for Arctic": "Casaco de Pele (40 ouro) - Para o Ártico", "Garden Kit (30g)": "Kit de Jardim (30 ouro)",
		"Go East (Scorched Desert)": "Ir para Este (Deserto)", "Go North (River)": "Ir para Norte (Rio)", "Go South (Zoo)": "Ir para Sul (Zoo)",
		"Go West (Village)": "Ir para Oeste (Aldeia)", "Go back to Void": "Voltar ao Vazio", "Go to Guessing Table": "Ir à Mesa dos Copos",
		"Go to Knowledge Hall": "Ir ao Salão do Saber", "Go to Millionaire Hall": "Ir ao Salão dos Milionários",
		"Go to Mountain (Needs both Amulets)": "Ir à Montanha", "Go to the Forest": "Ir à Floresta", "Hit Troll": "Bater no Troll",
		"Leave": "Sair", "Leave Shop": "Sair da Loja", "Leave to Knowledge Hall": "Sair para o Salão do Saber",
		"Lift Cup 1 (10 gold)": "Levantar o Copo 1 (10 ouro)", "Lift Cup 2 (10 gold)": "Levantar o Copo 2 (10 ouro)",
		"Lift Cup 3 (10 gold)": "Levantar o Copo 3 (10 ouro)", "Meditate (+50 SP)": "Meditar (+50 PH)",
		"Minor Potion (20g) - Heals 30 HP": "Poção Menor (20 ouro) - Cura 30", "North (Arctic Peaks)": "Norte (Picos do Ártico)",
		"North (Frost Cliffs)": "Norte (Falésias Geladas)", "Offer the Moon Pearl": "Oferecer a Pérola da Lua",
		"Offer the Three Signs": "Oferecer os Três Sinais", "Prime Meat (20g)": "Carne (20 ouro)",
		"Recover the Moon Pearl": "Recuperar a Pérola da Lua", "Return through Portal": "Voltar pelo Portal",
		"Return to the Forest": "Voltar à Floresta", "Return to the Harbor": "Voltar ao Porto", "Return to the Mountain": "Voltar à Montanha",
		"Return to the Village": "Voltar à Aldeia", "Run": "Fugir", "Run away": "Fugir", "Run back to Forest": "Fugir para a Floresta",
		"Search for loot": "Procurar tesouros", "Search for the Sphinx": "Procurar a Esfinge", "Slay the Dragon": "Derrotar o Dragão",
		"South (Back to Entrance)": "Sul (Voltar à Entrada)", "South (Back to River)": "Sul (Voltar ao Rio)", "South (Forest)": "Sul (Floresta)",
		"Start Millionaire Game": "Começar o Jogo do Milionário", "Steel Sword (50g)": "Espada de Aço (50 ouro)",
		"Strike with all your might": "Atacar com toda a força", "Study the Ancient Tablets": "Estudar as Tábuas Antigas",
		"Take the Hidden Trail (Ruins)": "Seguir o Trilho Escondido (Ruínas)", "Tend Garden (Needs Kit)": "Cuidar do Jardim",
		"The Wind": "O Vento", "Try to reboot the world (Run)": "Tentar reiniciar o mundo (Fugir)", "Visit Zen Garden": "Visitar o Jardim Zen",
		"Visit the Wise Man": "Visitar o Sábio", "Water Skin (10g) - Required for Desert": "Cantil (10 ouro) - Para o Deserto",
		"West (Back to Entrance)": "Oeste (Voltar à Entrada)", "West (Back to Forest)": "Oeste (Voltar à Floresta)",
		"West (Back to River)": "Oeste (Voltar ao Rio)",

		"Health": "Vida", "Exp   ": "Exp   ", "Gold": "Ouro", "SP": "PH", "Items": "Objectos", "Location": "Local",
		"Connection: Online": "Ligação: online", "Connection: Offline (Play alone)": "Ligação: offline (jogas sozinho)",
		"Last result": "Último resultado", "Select an option: ": "Escolhe uma opção: ", "Guide": "Guia",
		"You walk towards a majestic marble building.": "Caminhas até um majestoso edifício de mármore.",
		"Only empty code is left.": "Só resta código vazio.",
		"Your mind is already calm. Meditate again after your next level.": "A tua mente já está calma. Volta a meditar no próximo nível.",
		"Waves and gulls. The supply cache is already empty.": "Ondas e gaivotas. O esconderijo já está vazio.",
		"Numbers in the menus move you around, buy things and fight.": "Os números dos menus servem para andar, comprar e lutar.",
		"Say hello to other players with ready-made phrases.": "Cumprimenta outros jogadores com frases feitas.",
		"Answer quizzes: they get harder as you get better.": "Responde a perguntas: ficam mais difíceis à medida que melhoras.",
		"Stuck? Open the Guide for a hint, your journal and the map.": "Sem saber o que fazer? Abre o Guia para veres uma dica, o diário e o mapa.",
		"Chat": "Conversa", "Quizzes": "Perguntas", "Help": "Ajuda",
	} {
		exactTranslations[en] = pt
	}
	for id, pt := range map[string]string{
		"cave": "Uma gruta húmida com um troll.", "frost_giant": "O Gigante de Gelo ruge!", "boss_1x1x1x1": "1x1x1x1 está a distorcer a realidade!",
	} {
		roomTranslations[id] = pt
	}
}
