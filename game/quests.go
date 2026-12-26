package game

import (
	"strings"
	"time"
)

type Party struct {
	ID                    string
	LeaderID              string
	LeaderName            string
	MemberIDs             []string
	QuestKey              string
	QuestStatus           string
	QuestPhase            string
	QuestPhaseProgress    int
	QuestPhaseGoal        int
	QuestPhaseIndex       int
	QuestDungeonPhase     bool
	QuestName             string
	QuestGoal             int
	QuestProgress         int
	QuestPhaseKey         string
	QuestPhaseName        string
	QuestPhaseDescription string
	QuestRewardDamage     int
	QuestRewardTurns      int
	QuestRewardGold       int
	QuestRewardRelic      string
	QuestGuardReduction   int
	QuestGuardTurns       int
	QuestCooldownUntil    time.Time
	QuestLog              []string
	CreatedAt             time.Time
	UpdatedAt             time.Time
}

type partyQuestDefinition struct {
	Key            string
	Name           string
	RewardDamage   int
	RewardTurns    int
	RewardGold     int
	RewardRelic    string
	GuardReduction int
	GuardTurns     int
	Description    string
	Phases         []partyQuestPhaseDefinition
}

type partyQuestPhaseDefinition struct {
	Key         string
	Name        string
	Goal        int
	RoomID      string
	Description string
}

func partyQuestDefinitions() map[string]partyQuestDefinition {
	return map[string]partyQuestDefinition{
		"monster-hunt": {
			Key:            "monster-hunt",
			Name:           "Monster Hunt",
			RewardDamage:   12,
			RewardTurns:    3,
			RewardGold:     180,
			RewardRelic:    "Hunter's Claw",
			GuardReduction: 8,
			GuardTurns:     2,
			Description:    "Track, clear, and defeat a hidden beast pack across a three-phase dungeon. Party wins rally, guard, gold, and a relic on completion.",
			Phases: []partyQuestPhaseDefinition{
				{Key: "trail", Name: "Trail the Beasts", Goal: 1, RoomID: "party_hunt_gate", Description: "Enter the beast trail and break through the outer sentries."},
				{Key: "lair", Name: "Clear the Lair", Goal: 2, RoomID: "party_hunt_depths", Description: "Defeat the lesser beasts and force your way deeper."},
				{Key: "alpha", Name: "Hunt the Alpha", Goal: 1, RoomID: "party_hunt_vault", Description: "Confront the alpha guardian and finish the hunt."},
			},
		},
		"void-expedition": {
			Key:            "void-expedition",
			Name:           "Void Expedition",
			RewardDamage:   8,
			RewardTurns:    3,
			RewardGold:     220,
			RewardRelic:    "Null Compass",
			GuardReduction: 12,
			GuardTurns:     2,
			Description:    "Walk through a shifting dungeon of code and seal the core before it rewrites the party.",
			Phases: []partyQuestPhaseDefinition{
				{Key: "trace", Name: "Map the Static", Goal: 1, RoomID: "party_void_gate", Description: "Find the stable route through the flickering entrance."},
				{Key: "fracture", Name: "Break the Fractures", Goal: 2, RoomID: "party_void_depths", Description: "Shatter the data walls and suppress the distortions."},
				{Key: "core", Name: "Seal the Core", Goal: 1, RoomID: "party_void_core", Description: "Confront the core guardian and seal the breach."},
			},
		},
		"frost-pact": {
			Key:            "frost-pact",
			Name:           "Frost Pact",
			RewardDamage:   10,
			RewardTurns:    3,
			RewardGold:     200,
			RewardRelic:    "Wyrmfang Sigil",
			GuardReduction: 10,
			GuardTurns:     2,
			Description:    "Seal a cursed glacier and end the Frost Wyrm's pact with the mountain.",
			Phases: []partyQuestPhaseDefinition{
				{Key: "cross", Name: "Cross the Glacier", Goal: 1, RoomID: "party_frost_gate", Description: "Reach the frozen gate and break the outer ward."},
				{Key: "ward", Name: "Break the Ward", Goal: 2, RoomID: "party_frost_depths", Description: "Shatter the glacier ward and force the wyrm deeper."},
				{Key: "wyrm", Name: "Face the Frost Wyrm", Goal: 1, RoomID: "party_frost_peak", Description: "Defeat the Frost Wyrm at the mountain peak."},
			},
		},
		"sun-covenant": {
			Key:            "sun-covenant",
			Name:           "Sun Covenant",
			RewardDamage:   14,
			RewardTurns:    4,
			RewardGold:     240,
			RewardRelic:    "Sunfire Prism",
			GuardReduction: 11,
			GuardTurns:     2,
			Description:    "Carry the party through a sacred dune temple and bind the Sunbound Colossus before dawn breaks fully.",
			Phases: []partyQuestPhaseDefinition{
				{Key: "dawn", Name: "Raise the Dawn Gate", Goal: 1, RoomID: "party_sun_gate", Description: "Light the sun gate and force the temple to open."},
				{Key: "dunes", Name: "Break the Burning Dunes", Goal: 2, RoomID: "party_sun_depths", Description: "Crack the dune wards and survive the radiant sandstorm."},
				{Key: "crown", Name: "Face the Sunbound Colossus", Goal: 1, RoomID: "party_sun_crown", Description: "Climb to the crown chamber and break the colossus."},
			},
		},
	}
}

func questPhaseAt(def partyQuestDefinition, index int) (partyQuestPhaseDefinition, bool) {
	if index < 0 || index >= len(def.Phases) {
		return partyQuestPhaseDefinition{}, false
	}
	return def.Phases[index], true
}

func syncPartyQuestState(gs *GameState, party *Party) {
	if gs == nil {
		return
	}
	if party == nil {
		gs.ClearPartyQuestState()
		return
	}

	gs.PartyQuestKey = party.QuestKey
	gs.PartyQuestName = party.QuestName
	gs.PartyQuestStatus = party.QuestStatus
	gs.PartyQuestPhase = party.QuestPhaseName
	gs.PartyQuestPhaseIndex = party.QuestPhaseIndex
	gs.PartyQuestPhaseGoal = party.QuestPhaseGoal
	gs.PartyQuestPhaseProgress = party.QuestPhaseProgress
	gs.PartyQuestRewardGold = party.QuestRewardGold
	gs.PartyQuestRewardRelic = party.QuestRewardRelic
}

func partyQuestProgressSummary(questName, phaseName string, progress, goal int) (string, int, int) {
	label := strings.TrimSpace(phaseName)
	if label == "" {
		label = strings.TrimSpace(questName)
	}
	return label, progress, goal
}

func partyQuestCompletionRewards(party *Party) (damageBonus, turns, guardReduction, guardTurns, gold int, relic string) {
	if party == nil {
		return 10, 3, 8, 2, 150, randomRelic()
	}

	damageBonus = party.QuestRewardDamage
	turns = party.QuestRewardTurns
	guardReduction = party.QuestGuardReduction
	guardTurns = party.QuestGuardTurns
	gold = party.QuestRewardGold
	relic = strings.TrimSpace(party.QuestRewardRelic)

	if damageBonus <= 0 {
		damageBonus = 10
	}
	if turns <= 0 {
		turns = 3
	}
	if guardReduction <= 0 {
		guardReduction = 8
	}
	if guardTurns <= 0 {
		guardTurns = 2
	}
	if gold <= 0 {
		gold = 150
	}
	if relic == "" {
		relic = randomRelic()
	}
	return
}

func partyQuestCooldownRemaining(party *Party) time.Duration {
	if party == nil || party.QuestCooldownUntil.IsZero() {
		return 0
	}
	return time.Until(party.QuestCooldownUntil)
}

func containsString(values []string, needle string) bool {
	for _, value := range values {
		if value == needle {
			return true
		}
	}
	return false
}

func removeString(values []string, needle string) []string {
	out := values[:0]
	for _, value := range values {
		if value != needle {
			out = append(out, value)
		}
	}
	return out
}

func randomRelic() string {
	relics := []string{
		"Amber Compass",
		"Moonglass Charm",
		"Sunken Coin",
		"Runed Feather",
		"Prismatic Seed",
		"Sunfire Prism",
	}
	return relics[int(time.Now().UnixNano())%len(relics)]
}
