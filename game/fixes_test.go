package game

import (
	"bufio"
	"strings"
	"testing"
)

func TestSlayingTheDragonIsAWinNotADeath(t *testing.T) {
	gs := NewGameState(1, "t")
	gs.World = CreateWorld()
	gs.CurrentRoomID = "mountain"
	gs.Level = 4
	gs.HasSteelSword = true
	for range 30 {
		gs.Health = gs.MaxHealth
		gs.World["mountain"].Actions[0].Result(gs)
		if gs.IsGameOver {
			break
		}
	}
	if !gs.HasWon() {
		t.Fatal("dragon slain but not counted as a win")
	}
	gs.Health = 0
	if gs.HasWon() {
		t.Fatal("a dead hero has not won")
	}
}

func TestOnlineMenuCannotTeleportOrFakeInvites(t *testing.T) {
	e := &Engine{State: NewGameState(1, "t"), Online: &OnlineService{}}
	for _, s := range e.buildOnlineSections(bufio.NewReader(strings.NewReader(""))) {
		for _, a := range s.Actions {
			if strings.HasPrefix(a.ID, "go_") || a.ID == "invite" || a.ID == "create_party" {
				t.Fatalf("menu still offers %s", a.ID)
			}
		}
	}
}

func TestSlotChoice(t *testing.T) {
	for in, want := range map[string]SlotChoice{"1\n": SlotContinue, "2": SlotOverwrite, "": SlotAskAgain, "y": SlotAskAgain} {
		if got := ParseSlotChoice(in); got != want {
			t.Errorf("%q = %v, want %v", in, got, want)
		}
	}
}
