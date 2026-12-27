package game

import (
	"bufio"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"
)

type Engine struct {
	State   *GameState
	Store   *Store
	Online  *OnlineService
	WiseMan *WiseManService
	room    RoomState
	saveErr error
	learner *Learner // quiz progress not yet written
}

type MenuSection struct {
	Title   string
	Actions []Action
}

func NewEngine(initialState *GameState, store *Store, online *OnlineService, wiseMan *WiseManService) *Engine {
	return &Engine{State: initialState, Store: store, Online: online, WiseMan: wiseMan}
}

func (e *Engine) RunMillionaireGame(reader *bufio.Reader) {
	lang := e.State.Language
	for {
		var board Leaderboard
		if e.Online.Enabled() {
			board, _ = e.Online.Leaderboard()
		}
		// Points and lifelines start again each week.
		if board.Week != "" && board.Week != e.State.MillionaireStreakID {
			e.State.MillionaireStreakID = board.Week
			e.State.MillionairePoints = 0
			e.State.LifelineAudienceUsed = false
			e.State.LifelineWiseManUsed = false
			e.persist()
		}

		ClearScreen()
		fmt.Println(ColorYellow + "=== " + tr(lang, "MILLIONAIRE HALL", "SALÃO DOS MILIONÁRIOS") + " ===" + ColorReset)
		fmt.Printf("%s: %d\n\n", tr(lang, "Your points", "Os teus pontos"), e.State.MillionairePoints)
		if len(board.Scores) > 0 {
			fmt.Println("--- " + tr(lang, "THIS WEEK, JUST FOR FUN", "ESTA SEMANA, SÓ POR DIVERSÃO") + " ---")
			for i, s := range board.Scores {
				fmt.Printf("[%d] %s - %d\n", i+1, s.Name, s.Score)
			}
			fmt.Println()
		}

		fmt.Println("1) " + tr(lang, "Answer a question", "Responder a uma pergunta"))
		fmt.Println("2) " + tr(lang, "Leave", "Sair"))
		fmt.Print("\n" + tr(lang, "Select: ", "Escolhe: "))
		input, err := reader.ReadString('\n')
		input = strings.TrimSpace(input)
		if err != nil || input == "2" || input == "exit" {
			return
		}
		if input == "1" {
			for e.handleMillionaireChallenge(reader) {
			}
		}
	}
}

func (e *Engine) handleMillionaireChallenge(reader *bufio.Reader) bool {
	lang := e.State.Language
	var challenge EducationalChallenge
	var order []int // canonical option numbers, only for bank questions
	questionID := ""
	err := errors.New("no own ai")
	if e.WiseMan.Configured() {
		challenge, err = e.WiseMan.GenerateMillionaireChallenge(e.State)
	}
	if err != nil {
		questionID = randomQuestionID(3)
		question, _ := QuestionByID(questionID, lang)
		challenge, order = question.Shuffled()
	}

	for {
		ClearScreen()
		fmt.Println(ColorYellow + "--- " + tr(lang, "QUESTION", "PERGUNTA") + " ---" + ColorReset)
		fmt.Println(challenge.Question)
		for i, opt := range challenge.Options {
			fmt.Printf("%d) %s\n", i+1, opt)
		}
		fmt.Println()

		audience := e.Online.Enabled() && questionID != "" && !e.State.LifelineAudienceUsed
		wise := e.WiseMan.Ready() && !e.State.LifelineWiseManUsed
		if audience {
			fmt.Println("A) " + tr(lang, "Ask the audience", "Perguntar ao público"))
		}
		if wise {
			fmt.Println("W) " + tr(lang, "Ask the Wise Man", "Perguntar ao Sábio"))
		}

		fmt.Print("\n" + tr(lang, "Your answer (1-4), a lifeline, or 0 to leave: ", "A tua resposta (1-4), uma ajuda, ou 0 para sair: "))
		input, err := reader.ReadString('\n')
		input = strings.ToUpper(strings.TrimSpace(input))
		if err != nil || input == "0" {
			return false
		}

		if input == "A" && audience {
			votes, err := e.Online.Audience(questionID)
			total := votes[0] + votes[1] + votes[2] + votes[3]
			switch {
			case err != nil || total == 0:
				fmt.Println(tr(lang, "Nobody has answered this one yet. You keep the lifeline.", "Ainda ninguém respondeu a esta. Ficas com a ajuda."))
			default:
				e.State.LifelineAudienceUsed = true
				e.persist()
				for i, canonical := range order {
					fmt.Printf("%d) %d%%\n", i+1, votes[canonical]*100/total)
				}
			}
			waitForEnter(reader, lang)
			continue
		}

		if input == "W" && wise {
			answer, err := e.WiseMan.AskWiseManWithSearch(e.State, challenge.Question)
			if err != nil {
				fmt.Println(tr(lang, "The Wise Man cannot answer now.", "O Sábio não pode responder agora."))
			} else {
				e.State.LifelineWiseManUsed = true
				e.persist()
				fmt.Printf("\n%s\n", answer)
			}
			waitForEnter(reader, lang)
			continue
		}

		choice, err := strconv.Atoi(input)
		if err != nil || choice < 1 || choice > 4 {
			continue
		}
		if e.Online.Enabled() && questionID != "" {
			_ = e.Online.RecordAnswer(questionID, order[choice-1])
		}
		if choice == challenge.CorrectIndex+1 {
			e.State.MillionairePoints += 100
			e.State.Gold += 50
			if e.Online.Enabled() && e.Online.AddScore(e.State) != nil {
				fmt.Println(tr(lang, "(This point could not be added to the weekly board.)", "(Este ponto não entrou na tabela da semana.)"))
			}
			fmt.Println(ColorGreen + tr(lang, "CORRECT! +100 points and 50 gold.", "CERTO! +100 pontos e 50 de ouro.") + ColorReset)
			e.persist()
			time.Sleep(2 * time.Second)
			return true
		}
		e.State.Gold = max(e.State.Gold-50, 0)
		fmt.Println(ColorRed + tr(lang, "WRONG! -50 gold.", "ERRADO! -50 de ouro.") + ColorReset)
		fmt.Printf("%s: %s\n", tr(lang, "The correct answer was", "A resposta certa era"), challenge.CorrectAnswer)
		e.persist()
		time.Sleep(3 * time.Second)
		return false
	}
}

func waitForEnter(reader *bufio.Reader, lang string) {
	fmt.Print("\n" + tr(lang, "Press Enter to continue...", "Carrega em Enter para continuar..."))
	_, _ = reader.ReadString('\n')
}

func (e *Engine) RunMiniGame(gameName, choice string) string {
	if gameName == "guessing_game" {
		if e.State.Gold < 10 {
			return TranslateText(e.State.Language, "You don't have enough gold!")
		}
		e.State.Gold -= 10
		winningCup := strconv.Itoa(rand.Intn(3) + 1)
		if choice == winningCup {
			e.State.Gold += 30
			return fmt.Sprintf("%s! %s.",
				TranslateText(e.State.Language, "Correct"),
				TranslateText(e.State.Language, "You guessed correctly! You won 30 gold!"))
		}
		return fmt.Sprintf("%s. %s",
			TranslateText(e.State.Language, "Wrong cup! Better luck next time."),
			fmt.Sprintf(TranslateText(e.State.Language, "The pearl was in cup %s."), winningCup))
	}
	return "Unknown mini-game"
}

func (e *Engine) RunEducationalChallenge(reader *bufio.Reader) bool {
	learner := Learner{Level: 1}
	if e.Store != nil {
		learner = e.Store.LoadLearner(e.State.ID)
	}
	questionID := learner.Next()
	question, ok := QuestionByID(questionID, e.State.Language)
	if !ok { // a saved question that no longer exists
		questionID = randomQuestionID(learner.Level)
		question, _ = QuestionByID(questionID, e.State.Language)
	}
	challenge, _ := question.Shuffled()

	ClearScreen()
	fmt.Println(ColorCyan + TranslateText(e.State.Language, "The Wise Man appears with a challenge!") + ColorReset)
	fmt.Printf("\n%s\n", challenge.Question)
	for i, opt := range challenge.Options {
		fmt.Printf("%d) %s\n", i+1, opt)
	}

	var choice int
	for choice < 1 || choice > len(challenge.Options) {
		fmt.Print("\n" + TranslateText(e.State.Language, "Choose the correct answer: "))
		input, err := reader.ReadString('\n')
		if err != nil {
			return false
		}
		choice, _ = strconv.Atoi(strings.TrimSpace(input))
	}
	right := choice == challenge.CorrectIndex+1
	learner.Record(questionID, right)
	e.learner = &learner // written with the rewards below

	if right {
		e.State.Gold += 50
		e.State.ConsecutiveWrongAnswers = 0
		fmt.Println(ColorGreen + TranslateText(e.State.Language, "Correct! You earned 50 gold.") + ColorReset)
		_ = e.persist() // a failure is shown on the next screen
		time.Sleep(2 * time.Second)
		return true
	}

	// Wrong answer
	e.State.Gold -= 50
	if e.State.Gold < 0 {
		e.State.Gold = 0
	}
	e.State.ConsecutiveWrongAnswers++
	fmt.Println(ColorRed + TranslateText(e.State.Language, "Wrong answer! You lost 50 gold.") + ColorReset)
	fmt.Printf("%s: %s\n", TranslateText(e.State.Language, "The correct answer was"), challenge.CorrectAnswer)

	if e.State.ConsecutiveWrongAnswers >= 3 {
		e.State.Health -= 10
		e.State.ConsecutiveWrongAnswers = 0
		fmt.Println(ColorRed + TranslateText(e.State.Language, "That's 3 wrong in a row! You lost 10 Health.") + ColorReset)
		if e.State.Health <= 0 {
			e.State.Health = 0
			e.State.IsGameOver = true
		}
	}

	_ = e.persist() // a failure is shown on the next screen
	time.Sleep(3 * time.Second)
	return false
}

func (e *Engine) Run() {
	reader := bufio.NewReader(os.Stdin)
	rand.Seed(time.Now().UnixNano())

	if !e.State.HasSeenTutorial {
		ShowTutorial(e.State.Language)
		e.State.HasSeenTutorial = true
		e.persist()
		fmt.Println("\n" + TranslateText(e.State.Language, "Press Enter to start your adventure..."))
		reader.ReadString('\n')
	}

	for !e.State.IsGameOver {
		e.refreshRoom()
		ClearScreen()

		PrintHeader(e.State, e.State.Language, e.wiseManStatus())
		e.printConnectivity()
		e.printRoom()
		e.printSaveWarning()
		PrintRecentAction(e.State)

		art := GetArt(e.State.CurrentRoomID)
		if art != "" {
			fmt.Println(ColorYellow + art + ColorReset)
		}

		if e.State.World[e.State.CurrentRoomID] == nil {
			e.State.CurrentRoomID = "village"
		}
		currentRoom := e.State.World[e.State.CurrentRoomID]
		fmt.Printf("\n%s\n\n", TranslateRoomDescription(e.State.Language, currentRoom.ID, currentRoom.Description))

		var movementActions []Action
		var roomActions []Action
		for _, action := range currentRoom.Actions {
			if action.IsAvailable != nil && !action.IsAvailable(e.State) {
				continue
			}
			if action.Type == MoveAction {
				movementActions = append(movementActions, action)
				continue
			}
			roomActions = append(roomActions, action)
		}

		sections := []MenuSection{}
		if len(movementActions) > 0 {
			sections = append(sections, MenuSection{Title: "Movement", Actions: movementActions})
		}
		if len(roomActions) > 0 {
			sections = append(sections, MenuSection{Title: "Room", Actions: roomActions})
		}
		sections = append(sections, e.buildOnlineSections(reader)...)
		sections = append(sections, e.buildSupportSections(reader)...)

		availableActions := e.printMenuSections(sections, e.State.Language)
		if len(availableActions) == 0 {
			fmt.Println(TranslateText(e.State.Language, "No actions are available right now."))
			time.Sleep(2 * time.Second)
			continue
		}

		fmt.Print("\n" + TranslateText(e.State.Language, "Select an option: "))
		input, err := reader.ReadString('\n')
		if err != nil { // input closed: save, or at least say why not
			e.saveBeforeLeaving(reader)
			return
		}
		input = strings.TrimSpace(input)

		if input == "exit" || input == "quit" {
			if e.saveBeforeLeaving(reader) {
				return
			}
			continue
		}

		choice, err := strconv.Atoi(input)
		if err == nil && choice > 0 && choice <= len(availableActions) {
			action := availableActions[choice-1]
			resultMsg := action.Result(e.State)

			if strings.HasPrefix(resultMsg, "CHALLENGE_REQUIRED:") {
				targetRoom := strings.TrimPrefix(resultMsg, "CHALLENGE_REQUIRED:")
				if targetRoom == "millionaire" {
					e.RunMillionaireGame(reader)
					resultMsg = "" // RunMillionaireGame handles its own UI
				} else if e.RunEducationalChallenge(reader) {
					e.State.Transition(targetRoom)
					resultMsg = TranslateText(e.State.Language, "You passed the challenge and entered!")
				} else {
					resultMsg = TranslateText(e.State.Language, "You failed the Wise Man's challenge.")
				}
			}

			if strings.HasPrefix(resultMsg, "MINI_GAME:") {
				parts := strings.Split(resultMsg, ":")
				if len(parts) >= 3 {
					gameName := parts[1]
					choice := parts[2]
					resultMsg = e.RunMiniGame(gameName, choice)
				}
			}

			if resultMsg == "" { // the action showed its own screen
				continue
			}

			// Check Level Up after action
			levelUpMsg := e.State.CheckLevelUp()
			resultMsg += levelUpMsg

			// Show result briefly
			ClearScreen()
			PrintHeader(e.State, e.State.Language, e.wiseManStatus())
			e.printConnectivity()
			e.printRoom()
			PrintRecentAction(e.State)
			fmt.Printf("\n%s\n", TranslateText(e.State.Language, resultMsg))
			e.State.LastActionMessage = resultMsg
			if e.persist() != nil {
				e.printSaveWarning()
			}
			time.Sleep(2 * time.Second)
		} else {
			fmt.Println(TranslateText(e.State.Language, "Invalid selection."))
			time.Sleep(2 * time.Second)
		}
	}

	if e.State.IsGameOver {
		ClearScreen()
		if e.State.HasWon() {
			fmt.Println(ColorGreen + TranslateText(e.State.Language, "Y O U   W I N !") + ColorReset)
			fmt.Println("\n" + TranslateText(e.State.Language, e.State.LastActionMessage))
		} else {
			fmt.Println(ColorRed + TranslateText(e.State.Language, "G A M E   O V E R") + ColorReset)
			if speech := e.wiseManDeathSpeech(); speech != "" {
				fmt.Println("\n" + TranslateText(e.State.Language, speech))
			}
		}
		e.retrySave(reader)
		fmt.Print("\n" + TranslateText(e.State.Language, "Try again? (yes/no): "))
		input, _ := reader.ReadString('\n')
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(input)), "y") {
			e.State.ResetRun()
			e.persist()
			e.Run()
		}
	}
}

func (e *Engine) persist() error {
	e.saveErr = nil
	if e.Store == nil {
		return nil
	}
	var also []string
	if e.learner != nil {
		query, err := learnerSQL(e.State.ID, *e.learner)
		if err != nil {
			e.saveErr = err
			return err
		}
		also = append(also, query)
	}
	if e.saveErr = e.Store.SaveGame(e.State, also...); e.saveErr == nil {
		e.learner = nil
	}
	return e.saveErr
}

func (e *Engine) printSaveWarning() {
	if e.saveErr != nil {
		fmt.Printf("%s%s: %v%s\n", ColorRed, tr(e.State.Language, "Your game is NOT saved", "O jogo NÃO foi gravado"), e.saveErr, ColorReset)
	}
}

// saveBeforeLeaving reports whether it is fine to quit: saved, or the player chose to lose the progress.
func (e *Engine) saveBeforeLeaving(reader *bufio.Reader) bool {
	e.retrySave(reader)
	if e.saveErr == nil {
		fmt.Println(TranslateText(e.State.Language, "Game Saved. Goodbye!"))
	}
	return true
}

// retrySave keeps trying until the game is saved, or the player or a closed input gives up.
func (e *Engine) retrySave(reader *bufio.Reader) {
	for e.persist() != nil {
		e.printSaveWarning()
		fmt.Print(tr(e.State.Language, "Press Enter to try again, or type quit to leave without saving: ", "Carrega em Enter para tentar de novo, ou escreve quit para sair sem gravar: "))
		input, err := reader.ReadString('\n')
		if err != nil || strings.TrimSpace(input) == "quit" {
			return
		}
	}
}

func (e *Engine) refreshRoom() {
	e.room = RoomState{}
	if !e.Online.Enabled() {
		return
	}
	if room, err := e.Online.Beat(e.State); err == nil {
		e.room = room
	}
}

func (e *Engine) wiseManStatus() string {
	if !e.WiseMan.Ready() {
		return "Offline"
	}
	return "Online"
}

func (e *Engine) printConnectivity() {
	if e.Online == nil || !e.Online.Enabled() {
		fmt.Println(ColorRed + TranslateText(e.State.Language, "Connection: Offline (Play alone)") + ColorReset)
		return
	}
	fmt.Println(ColorGreen + TranslateText(e.State.Language, "Connection: Online") + ColorReset)
}

func (e *Engine) printRoom() {
	lang := e.State.Language
	if e.room.You != "" {
		fmt.Printf("%s: %s\n", tr(lang, "Other players see you as", "Os outros jogadores vêem-te como"), e.room.You)
	}
	if len(e.room.Players) > 0 {
		var names []string
		for _, p := range e.room.Players {
			names = append(names, fmt.Sprintf("%s (%s)", p.Name, TranslateRoomName(lang, p.Room)))
		}
		fmt.Printf("%s%s:%s %s\n", ColorYellow, tr(lang, "Online players", "Jogadores online"), ColorReset, strings.Join(names, ", "))
	}
	for _, m := range e.room.Messages {
		if m.Phrase >= 0 && m.Phrase < len(chatPhrases) {
			where := ""
			if m.Room != "" {
				where = " (" + TranslateRoomName(lang, m.Room) + ")"
			}
			fmt.Printf("%s%s: %s\n", m.Name, where, tr(lang, chatPhrases[m.Phrase][0], chatPhrases[m.Phrase][1]))
		}
	}
}

func (e *Engine) buildOnlineSections(reader *bufio.Reader) []MenuSection {
	if !e.Online.Enabled() {
		return nil
	}
	family := Action{ID: "family", Description: tr(e.State.Language, "Family code", "Código de família"), Result: func(gs *GameState) string {
		if code := e.Online.Family(); code != "" {
			fmt.Printf("%s: %s\n", tr(gs.Language, "Your family code", "O teu código de família"), code)
		}
		fmt.Println(tr(gs.Language, "1) Make a new code\n2) Type a family code\n3) Play with everyone", "1) Criar um código novo\n2) Escrever um código de família\n3) Jogar com toda a gente"))
		fmt.Print(tr(gs.Language, "Select: ", "Escolhe: "))
		input, _ := reader.ReadString('\n')
		var code string
		switch strings.TrimSpace(input) {
		case "1":
			made, err := NewFamilyCode()
			if err != nil {
				return tr(gs.Language, "Could not make a code.", "Não foi possível criar um código.")
			}
			code = made
		case "2":
			fmt.Print(tr(gs.Language, "Code: ", "Código: "))
			typed, _ := reader.ReadString('\n')
			if code = strings.TrimSpace(typed); code == "" {
				return ""
			}
		case "3":
		default:
			return ""
		}
		if err := e.Online.SetFamily(code); err != nil {
			return tr(gs.Language, "A family code has 8 letters and numbers.", "Um código de família tem 8 letras e números.")
		}
		if code == "" {
			return tr(gs.Language, "You are playing with everyone.", "Estás a jogar com toda a gente.")
		}
		return fmt.Sprintf("%s: %s", tr(gs.Language, "Only your family now. Share this code", "Agora só a tua família. Partilha este código"), e.Online.Family())
	}}
	return []MenuSection{{Title: "Chat", Actions: []Action{{
		ID:          "chat",
		Description: tr(e.State.Language, "Say something", "Dizer alguma coisa"),
		Result: func(gs *GameState) string {
			for i, p := range chatPhrases {
				fmt.Printf("%d) %s\n", i+1, tr(gs.Language, p[0], p[1]))
			}
			fmt.Print(tr(gs.Language, "Select: ", "Escolhe: "))
			input, _ := reader.ReadString('\n')
			n, err := strconv.Atoi(strings.TrimSpace(input))
			if err != nil || n < 1 || n > len(chatPhrases) {
				return tr(gs.Language, "Message cancelled.", "Mensagem cancelada.")
			}
			if err := e.Online.Say(gs, n-1); err != nil {
				return tr(gs.Language, "The message could not be sent.", "Não foi possível enviar a mensagem.")
			}
			return tr(gs.Language, "Message sent!", "Mensagem enviada!")
		},
	}, family}}}
}

func (e *Engine) buildSupportSections(reader *bufio.Reader) []MenuSection {
	var sections []MenuSection
	lang := e.State.Language

	// show prints a screen of its own and waits, so the action has no result line
	show := func(text string) string {
		ClearScreen()
		fmt.Println(text)
		waitForEnter(reader, lang)
		return ""
	}
	guide := []Action{
		{ID: "next_step", Description: tr(lang, "What should I do next?", "O que devo fazer a seguir?"), Result: func(gs *GameState) string { return NextStep(gs) }},
		{ID: "journal", Description: tr(lang, "Quest journal", "Diário de missões"), Result: func(gs *GameState) string { return show(Journal(gs)) }},
		{ID: "map", Description: tr(lang, "World map", "Mapa do mundo"), Result: func(gs *GameState) string { return show(WorldMap(gs)) }},
	}
	if e.State.CurrentRoomID == "sage_hut" && e.WiseMan.Ready() {
		guide = append(guide, Action{ID: "talk_wise", Description: tr(lang, "Talk to the Wise Man", "Falar com o Sábio"), Result: func(gs *GameState) string {
			fmt.Print(tr(gs.Language, "Your question: ", "A tua pergunta: "))
			question, _ := reader.ReadString('\n')
			if strings.TrimSpace(question) == "" {
				return ""
			}
			answer, err := e.WiseMan.Ask(gs, strings.TrimSpace(question))
			if err != nil {
				return show(tr(gs.Language, "The Wise Man cannot answer now.", "O Sábio não pode responder agora."))
			}
			return show(answer)
		}})
	}
	sections = append(sections, MenuSection{Title: tr(lang, "Guide", "Guia"), Actions: guide})

	settingsActions := []Action{
		{
			ID:          "language",
			Description: "Change language",
			Result: func(gs *GameState) string {
				languages := map[string]string{"en": "English", "pt": "Portuguese"}
				fmt.Println("Available languages:\nen) English\npt) Portuguese")
				fmt.Print("Select: ")
				input, _ := reader.ReadString('\n')
				input = strings.TrimSpace(input)
				if _, ok := languages[input]; !ok {
					return "Invalid language."
				}
				gs.Language = input
				return fmt.Sprintf("Language set to %s!", languages[input])
			},
		},
	}
	sections = append(sections, MenuSection{Title: "Settings", Actions: settingsActions})

	return sections
}

func (e *Engine) printMenuSections(sections []MenuSection, lang string) []Action {
	var allActions []Action
	for _, s := range sections {
		fmt.Printf("\n--- %s ---\n", TranslateText(lang, s.Title))
		for _, a := range s.Actions {
			allActions = append(allActions, a)
			fmt.Printf("%d) %s\n", len(allActions), TranslateActionDescription(lang, a.Description))
		}
	}
	return allActions
}

func (e *Engine) wiseManDeathSpeech() string {
	if e.WiseMan == nil {
		return ""
	}
	s, _ := e.WiseMan.Farewell(e.State)
	return s
}
