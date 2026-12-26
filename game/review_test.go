package game

import (
	"bufio"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func act(t *testing.T, gs *GameState, id string) (string, bool) {
	t.Helper()
	for _, a := range gs.World[gs.CurrentRoomID].Actions {
		if a.ID == id && (a.IsAvailable == nil || a.IsAvailable(gs)) {
			return a.Result(gs), true
		}
	}
	return "", false
}

func offered(gs *GameState, room, id string) bool {
	for _, a := range gs.World[room].Actions {
		if a.ID == id {
			return a.IsAvailable == nil || a.IsAvailable(gs)
		}
	}
	return false
}

func hero(room string) *GameState {
	gs := NewGameState(1, "Real Name")
	gs.World = CreateWorld()
	gs.CurrentRoomID = room
	return gs
}

// A save from before online_id and many other columns existed.
func TestOldSaveOpensAndIsBackedUp(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE saves (id INTEGER PRIMARY KEY, player_name TEXT NOT NULL, current_room_id TEXT NOT NULL, health INTEGER NOT NULL);
		INSERT INTO saves VALUES (1, 'Old', 'forest', 42);`); err != nil {
		t.Fatal(err)
	}
	db.Close()

	t.Setenv("MAGIC_ADVENTURE_DB_PATH", path)
	store, err := InitDB()
	if err != nil {
		t.Fatal(err)
	}
	gs, err := store.LoadSave(1)
	if err != nil || gs.PlayerName != "Old" || gs.Health != 42 || gs.OnlineID == "" {
		t.Fatalf("bad load: %v %+v", err, gs)
	}
	if err := store.SaveGame(gs); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path + ".bak"); err != nil {
		t.Fatal("no backup made before migrating")
	}
}

func TestSaveFailureIsReported(t *testing.T) {
	e := &Engine{State: hero("village"), Store: &Store{path: t.TempDir()}} // a folder cannot be a database
	if e.persist() == nil || e.saveErr == nil {
		t.Fatal("failed save went unnoticed")
	}
}

func TestHandedInItemsStayCollected(t *testing.T) {
	gs := hero("sage_hut")
	gs.HasMoonPearl = true
	act(t, gs, "offer_pearl")
	if offered(gs, "tide_caves", "recover_pearl") {
		t.Fatal("pearl can be recovered again")
	}
	gs.HasRuinsToken, gs.HasMoonCharm, gs.HasStarMap = true, true, true
	act(t, gs, "complete_triptych")
	for room, id := range map[string]string{"old_ruins": "study_ruins", "moonwell": "draw_moonlight", "observatory": "study_stars"} {
		if offered(gs, room, id) {
			t.Errorf("%s offered again", id)
		}
	}
}

func TestEncountersStartWithTheirOwnHealth(t *testing.T) {
	gs := hero("harbor")
	gs.MonsterHealth = 7 // left over from another fight
	act(t, gs, "go_tide_caves")
	act(t, gs, "recover_pearl")
	if gs.HasMoonPearl || gs.MonsterHealth < 40 {
		t.Fatalf("guardian had %d health", gs.MonsterHealth)
	}
}

func TestFrostGiantDiesOnce(t *testing.T) {
	gs := hero("frost_giant")
	gs.IsFrostGiantDead = true
	if offered(gs, "frost_giant", "fight") {
		t.Fatal("a dead giant can be fought again")
	}
}

func TestPoisonCanKill(t *testing.T) {
	gs := hero("village")
	gs.Health, gs.PlayerCombatStatus, gs.PlayerCombatTurns = 3, CombatStatusPoison, 1
	TickCombatStatuses(gs)
	if !gs.IsGameOver {
		t.Fatal("alive with no health")
	}
}

func TestDragonIsARealFight(t *testing.T) {
	gs := hero("desert")
	gs.HasSunAmulet, gs.HasIceCrystal, gs.HasSteelSword = true, true, true
	gs.Level, gs.BaseDamage, gs.MaxHealth, gs.Health = 4, 20, 175, 175
	act(t, gs, "go_mountain")
	turns := 0
	for ; !gs.IsGameOver && turns < 20; turns++ {
		act(t, gs, "fight_dragon")
	}
	if turns < 4 || !gs.HasWon() {
		t.Fatalf("turns=%d won=%v health=%d", turns, gs.HasWon(), gs.Health)
	}
	if !offered(hero("mountain"), "mountain", "go_desert") {
		t.Fatal("no way down the mountain")
	}
}

func TestHintNeverAsksForMoneyYouLack(t *testing.T) {
	gs := hero("village")
	gs.Gold, gs.Health = 0, 10
	if hint := NextStep(gs); strings.Contains(hint, "Buy a potion") {
		t.Fatal(hint)
	}
}

func TestTypedNameNeverLeavesTheDevice(t *testing.T) {
	var sent []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		sent = append(sent, string(body))
		_ = json.NewEncoder(w).Encode(map[string]any{})
	}))
	defer server.Close()
	o := &OnlineService{base: server.URL, client: server.Client()}
	gs := hero("village")
	_, _ = o.Beat(gs)
	_ = o.Say(gs, 0)
	_ = o.AddScore(gs)
	if strings.Contains(strings.Join(sent, ""), "Real Name") {
		t.Fatal(sent)
	}
}

func TestNewCharacterStartsLearningAfresh(t *testing.T) {
	t.Setenv("MAGIC_ADVENTURE_DB_PATH", filepath.Join(t.TempDir(), "l.db"))
	store, err := InitDB()
	if err != nil {
		t.Fatal(err)
	}
	_ = store.SaveLearner(2, Learner{Level: 3})
	if err := store.ForgetLearner(2); err != nil || store.LoadLearner(2).Level != 1 {
		t.Fatal("old learning kept", err)
	}
}

func TestMistypedAnswerCostsNothing(t *testing.T) {
	e := &Engine{State: hero("knowledge_hall")}
	e.RunEducationalChallenge(bufio.NewReader(strings.NewReader("banana\n9\n\n")))
	if e.State.Gold != 50 || e.State.ConsecutiveWrongAnswers != 0 {
		t.Fatalf("penalised: gold %d", e.State.Gold)
	}
}
