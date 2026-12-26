package game

import (
	"path/filepath"
	"strconv"
	"testing"
)

func TestSwordCountsOnce(t *testing.T) {
	gs := NewGameState(1, "t")
	before := AttackDamage(gs, 0)
	gs.World = CreateWorld()
	for _, a := range gs.World["shop"].Actions {
		if a.ID == "buy_sword" {
			a.Result(gs)
		}
	}
	if got := AttackDamage(gs, 0) - before; got != 20 {
		t.Fatalf("sword added %d", got)
	}
}

func TestOneOffRewardsSurviveSaving(t *testing.T) {
	store := &Store{path: filepath.Join(t.TempDir(), "s.db")}
	if err := store.ensureSchema(); err != nil {
		t.Fatal(err)
	}
	gs := NewGameState(1, "Zé's \"hero\"")
	if !gs.Once("lighthouse") || gs.Once("lighthouse") {
		t.Fatal("once is not once")
	}
	if err := store.SaveGame(gs); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.LoadSave(1)
	if err != nil || loaded.PlayerName != gs.PlayerName || loaded.Once("lighthouse") {
		t.Fatalf("lost on reload: %v %+v", err, loaded)
	}
	l := store.LoadLearner(1)
	l.Record("t:sun", false)
	if err := store.SaveLearner(1, l); err != nil || len(store.LoadLearner(1).Missed) != 1 {
		t.Fatal("learner not saved")
	}
}

func TestQuestionBankIsComplete(t *testing.T) {
	seen := map[string]bool{}
	for _, lang := range []string{"en", "pt"} {
		for _, line := range trivia {
			id := "t:" + splitID(line)
			q, ok := QuestionByID(id, lang)
			if !ok || q.Text == "" || q.Options[3] == "" {
				t.Fatalf("bad question %s %s", lang, id)
			}
			if lang == "en" && seen[id] {
				t.Fatalf("duplicate id %s", id)
			}
			seen[id] = true
		}
	}
	for level := 1; level <= 3; level++ {
		for range 300 {
			id := randomQuestionID(level)
			q, ok := QuestionByID(id, "pt")
			c, order := q.Shuffled()
			if !ok || order[c.CorrectIndex] != 0 || c.Options[c.CorrectIndex] != c.CorrectAnswer {
				t.Fatalf("broken challenge %s", id)
			}
			distinct := map[string]bool{}
			for _, o := range q.Options {
				distinct[o] = true
			}
			if len(distinct) != 4 {
				t.Fatalf("repeated options in %s: %v", id, q.Options)
			}
			if _, err := strconv.Atoi(q.Options[0]); id[0] == 'm' && err != nil {
				t.Fatalf("sum without a number: %s", id)
			}
		}
	}
}

func splitID(line string) string {
	for i := 2; i < len(line); i++ {
		if line[i] == '|' {
			return line[2:i]
		}
	}
	return ""
}

func TestDifficultyAdapts(t *testing.T) {
	l := Learner{Level: 1}
	for range 3 {
		l.Record("t:sun", true)
	}
	if l.Level != 2 {
		t.Fatalf("level %d after three right", l.Level)
	}
	l.Record("t:bee", false)
	l.Record("t:bee", false)
	if l.Level != 1 || len(l.Missed) != 1 {
		t.Fatalf("after two wrong: %+v", l)
	}
	l.Record("t:bee", true)
	if len(l.Missed) != 0 {
		t.Fatal("answered question still marked as missed")
	}
}

func TestHintAlwaysSaysSomething(t *testing.T) {
	gs := NewGameState(1, "t")
	gs.Language = "pt"
	if NextStep(gs) == "" || Journal(gs) == "" || WorldMap(gs) == "" {
		t.Fatal("empty guide")
	}
}
