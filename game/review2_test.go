package game

import (
	"bufio"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func oldSave(t *testing.T) (*Store, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "old.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE saves (id INTEGER PRIMARY KEY, player_name TEXT NOT NULL, current_room_id TEXT NOT NULL, health INTEGER NOT NULL);
		INSERT INTO saves VALUES (1, 'Old', 'forest', 42);`); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MAGIC_ADVENTURE_DB_PATH", path)
	store, err := InitDB()
	if err != nil {
		t.Fatal(err)
	}
	return store, path
}

func TestMigratedSaveIsPlayable(t *testing.T) {
	store, _ := oldSave(t)
	gs, err := store.LoadSave(1)
	if err != nil || gs.Level != 1 || gs.RequiredXP != 100 || gs.MaxHealth != 100 || gs.BaseDamage != 5 || gs.Health != 42 {
		t.Fatalf("unplayable: %v %+v", err, gs)
	}
	if gs.CheckLevelUp() != "" {
		t.Fatal("levelled up from nothing")
	}
}

func TestBackupRestoresAndIsNeverOverwritten(t *testing.T) {
	_, path := oldSave(t)
	db, err := sql.Open("sqlite", path+".bak")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var name string
	var tables int
	if err := db.QueryRow(`SELECT player_name FROM saves`).Scan(&name); err != nil || name != "Old" {
		t.Fatal("backup unreadable", err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE name = 'app_settings'`).Scan(&tables); err != nil || tables != 0 {
		t.Fatal("backup was taken after the file had already changed")
	}
	store := &Store{path: path}
	if err := os.WriteFile(path+".bak", []byte("earlier backup"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := store.backup(); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(path + ".bak"); string(data) != "earlier backup" {
		t.Fatal("earlier backup overwritten")
	}
}

// Every attack in the game, with a player who dies of poison or burn as the turn starts.
func TestFatalStatusEndsTheTurn(t *testing.T) {
	fought := 0
	for _, status := range []string{CombatStatusPoison, CombatStatusBurn} {
		for room, r := range CreateWorld() {
			for _, a := range r.Actions {
				gs := hero(room)
				gs.Health, gs.PlayerCombatStatus, gs.PlayerCombatTurns, gs.MonsterHealth = 3, status, 2, 1
				gs.Level, gs.PartySupport = 9, 2
				before := gs.Gold
				a.Result(gs)
				if gs.IsGameOver {
					fought++
				}
				if gs.IsGameOver && (gs.Gold != before || gs.CurrentRoomID != room || gs.Experience != 0 || gs.HasMoonPearl) {
					t.Errorf("%s/%s (%s): rewarded after death", room, a.ID, status)
				}
			}
		}
	}
	if fought < 30 {
		t.Fatalf("only %d fights were exercised", fought)
	}
}

func TestTheDeadDoNotLevelUp(t *testing.T) {
	gs := hero("forest")
	gs.IsGameOver, gs.Health, gs.Experience = true, 0, 500
	gs.CheckLevelUp()
	if gs.Health != 0 || gs.Level != 1 {
		t.Fatal("revived by levelling up")
	}
}

func TestTurnIsSavedTogether(t *testing.T) {
	store := &Store{path: filepath.Join(t.TempDir(), "s.db")}
	if err := store.ensureSchema(); err != nil {
		t.Fatal(err)
	}
	e := &Engine{State: hero("village"), Store: store, learner: &Learner{Level: 2}}
	if err := e.persist(); err != nil || e.learner != nil || store.LoadLearner(1).Level != 2 {
		t.Fatal("learning not saved with the game", err)
	}
	broken := &Engine{State: hero("village"), Store: &Store{path: t.TempDir()}, learner: &Learner{Level: 3}}
	if broken.persist() == nil || broken.learner == nil {
		t.Fatal("unsaved learning was dropped")
	}
}

func TestClosedInputStillReportsTheFailure(t *testing.T) {
	e := &Engine{State: hero("village"), Store: &Store{path: t.TempDir()}}
	e.saveBeforeLeaving(bufio.NewReader(strings.NewReader("")))
	if e.saveErr == nil {
		t.Fatal("failure lost")
	}
}

func TestLighthouseRecognisesTheBlessing(t *testing.T) {
	gs := hero("lighthouse")
	act(t, gs, "climb") // cache taken before the quest is done
	gs.HasSageBlessing = true
	if msg, _ := act(t, gs, "climb"); !strings.Contains(msg, "wise man's words") {
		t.Fatal(msg)
	}
}
