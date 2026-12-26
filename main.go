package main

import (
	"bufio"
	"fmt"
	"github.com/joho/godotenv"
	"log"
	"magicadventure/game"
	"os"
	"strconv"
	"strings"
)

func main() {
	// Load .env file if it exists
	godotenv.Load()

	store, err := game.InitDB()
	if err != nil {
		log.Fatalf("Could not initialize save store: %v", err)
	}
	defer store.Close()

	online := game.InitOnline(store)
	wiseman := game.NewWiseManService(store)
	wiseman.Online = online

	reader := bufio.NewReader(os.Stdin)
	game.ClearScreen()
	lang := game.EnsureLanguageConfigured(reader, store)
	fmt.Println(game.ColorCyan + game.TranslateText(lang, "Welcome to Magic Adventure 8.0!") + game.ColorReset)
	fmt.Println(game.TranslateText(lang, "Created by Dante Gomes with assistance from Gemini and Codex."))
	saves, err := store.GetAllSaves()
	if err != nil {
		log.Printf("Could not load saves: %v", err)
	}
	saveMap := make(map[int]game.GameState)
	for _, s := range saves {
		saveMap[s.ID] = s
	}

	fmt.Println("\n" + game.TranslateText(lang, "--- CHARACTER SLOTS ---"))
	for i := 1; i <= 5; i++ {
		if s, ok := saveMap[i]; ok {
			fmt.Printf("[%d] %s (%s %d) - %s\n", i, s.PlayerName, game.TranslateText(lang, "Lvl"), s.Level, game.TranslateRoomName(lang, s.CurrentRoomID))
		} else {
			fmt.Printf("[%d] %s\n", i, game.TranslateText(lang, "-- EMPTY SLOT --"))
		}
	}

	var gs *game.GameState
	var slotID int

	for {
		fmt.Print("\n" + game.TranslateText(lang, "Select a slot (1-5): "))
		input, readErr := reader.ReadString('\n')
		if readErr != nil {
			return
		}
		slotID, err = strconv.Atoi(strings.TrimSpace(input))
		if err == nil && slotID >= 1 && slotID <= 5 {
			break
		}
		fmt.Println(game.TranslateText(lang, "Invalid slot. Please enter 1-5."))
	}

	if s, ok := saveMap[slotID]; ok {
		fmt.Printf("\n%s: %s. \n1) %s\n2) %s\n", game.TranslateText(lang, "Selected"), s.PlayerName, game.TranslateText(lang, "Continue"), game.TranslateText(lang, "Overwrite (New Game)"))
		for gs == nil {
			fmt.Print(game.TranslateText(lang, "Select: "))
			input, readErr := reader.ReadString('\n')
			if readErr != nil {
				return
			}
			choice := game.ParseSlotChoice(input)
			if choice == game.SlotOverwrite {
				break
			}
			if choice == game.SlotContinue {
				gs = &s
				lang = game.NormalizeLanguage(s.Language)
			}
		}
	}

	if gs == nil {
		gs = createNewCharacter(reader, slotID, lang)
		if err := store.ForgetLearner(slotID); err != nil {
			log.Printf("Could not clear the old quiz history: %v", err)
		}
	}
	gs.Language = lang

	gs.World = game.CreateWorld()
	engine := game.NewEngine(gs, store, online, wiseman)
	engine.Run()
}

func createNewCharacter(reader *bufio.Reader, slotID int, lang string) *game.GameState {
	fmt.Print("\n" + game.TranslateText(lang, "Enter your character's name: "))
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)
	if name == "" {
		name = "Hero"
	}

	return game.NewGameState(slotID, name)
}
