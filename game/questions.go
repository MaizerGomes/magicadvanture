package game

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
)

// trivia lines: level|id|question|right|wrong|wrong|wrong|pergunta|certa|errada|errada|errada
// Both languages list the options in the same order, so audience votes match across languages.
var trivia = []string{
	"1|sun|What do we call the star at the centre of our solar system?|The Sun|The Moon|Mars|Sirius|Como se chama a estrela no centro do sistema solar?|Sol|Lua|Marte|Sírio",
	"1|legs|How many legs does a spider have?|8|6|10|4|Quantas patas tem uma aranha?|8|6|10|4",
	"1|bee|What do bees make?|Honey|Milk|Silk|Bread|O que fazem as abelhas?|Mel|Leite|Seda|Pão",
	"1|days|How many days are in a week?|7|5|10|12|Quantos dias tem uma semana?|7|5|10|12",
	"1|sky|What colour do you get by mixing blue and yellow?|Green|Purple|Orange|Brown|Que cor se obtém misturando azul e amarelo?|Verde|Roxo|Laranja|Castanho",
	"1|frog|Which animal starts life as a tadpole?|Frog|Lizard|Snake|Duck|Que animal começa a vida como girino?|Rã|Lagarto|Cobra|Pato",
	"2|planets|How many planets are in our solar system?|8|7|9|10|Quantos planetas tem o sistema solar?|8|7|9|10",
	"2|ocean|Which is the largest ocean on Earth?|Pacific|Atlantic|Indian|Arctic|Qual é o maior oceano da Terra?|Pacífico|Atlântico|Índico|Ártico",
	"2|moon|Who was the first person to walk on the Moon?|Neil Armstrong|Buzz Aldrin|Yuri Gagarin|John Glenn|Quem foi a primeira pessoa a caminhar na Lua?|Neil Armstrong|Buzz Aldrin|Yuri Gagarin|John Glenn",
	"2|mozambique|What is the capital of Mozambique?|Maputo|Beira|Nampula|Tete|Qual é a capital de Moçambique?|Maputo|Beira|Nampula|Tete",
	"2|portugal|What is the capital of Portugal?|Lisbon|Porto|Coimbra|Faro|Qual é a capital de Portugal?|Lisboa|Porto|Coimbra|Faro",
	"2|plants|Which gas do plants take in from the air?|Carbon dioxide|Oxygen|Helium|Hydrogen|Que gás é que as plantas retiram do ar?|Dióxido de carbono|Oxigénio|Hélio|Hidrogénio",
	"2|heart|Which organ pumps blood around the body?|Heart|Lungs|Liver|Stomach|Que órgão bombeia o sangue pelo corpo?|Coração|Pulmões|Fígado|Estômago",
	"2|whale|Which is the largest animal in the world?|Blue whale|Elephant|Giraffe|White shark|Qual é o maior animal do mundo?|Baleia-azul|Elefante|Girafa|Tubarão-branco",
	"2|africa|Which is the longest river in Africa?|Nile|Zambezi|Congo|Niger|Qual é o rio mais longo de África?|Nilo|Zambeze|Congo|Níger",
	"3|hydrogen|Which element has atomic number 1?|Hydrogen|Helium|Oxygen|Lithium|Que elemento tem o número atómico 1?|Hidrogénio|Hélio|Oxigénio|Lítio",
	"3|gold|What is the chemical symbol for gold?|Au|Ag|Gd|Go|Qual é o símbolo químico do ouro?|Au|Ag|Gd|Go",
	"3|australia|What is the capital of Australia?|Canberra|Sydney|Melbourne|Perth|Qual é a capital da Austrália?|Camberra|Sydney|Melbourne|Perth",
	"3|bones|About how many bones does an adult human have?|206|106|306|406|Quantos ossos tem, aproximadamente, um adulto?|206|106|306|406",
	"3|speed|What travels fastest?|Light|Sound|A jet|A rocket|O que viaja mais depressa?|A luz|O som|Um avião a jacto|Um foguetão",
	"3|independence|In which year did Mozambique become independent?|1975|1964|1980|1992|Em que ano se tornou Moçambique independente?|1975|1964|1980|1992",
	"3|jupiter|Which planet is the largest?|Jupiter|Saturn|Neptune|Earth|Qual é o maior planeta?|Júpiter|Saturno|Neptuno|Terra",
	"3|diamond|What is a diamond made of?|Carbon|Glass|Silver|Salt|De que é feito um diamante?|Carbono|Vidro|Prata|Sal",
	"3|desert|Which is the largest hot desert?|Sahara|Kalahari|Gobi|Namib|Qual é o maior deserto quente?|Sara|Calaári|Gobi|Namibe",
}

// Question is a bank question with its options in their canonical order; Right is always first.
type Question struct {
	ID      string
	Text    string
	Options [4]string
}

// QuestionByID rebuilds a trivia or maths question, so only the id needs saving.
func QuestionByID(id, lang string) (Question, bool) {
	if strings.HasPrefix(id, "m:") {
		return mathQuestion(id, lang)
	}
	for _, line := range trivia {
		f := strings.Split(line, "|")
		if "t:"+f[1] != id {
			continue
		}
		if NormalizeLanguage(lang) == LanguagePortuguese {
			f = f[5:] // question and options start here
		}
		return Question{ID: id, Text: f[2], Options: [4]string{f[3], f[4], f[5], f[6]}}, true
	}
	return Question{}, false
}

func mathQuestion(id, lang string) (Question, bool) {
	parts := strings.Split(id, ":")
	if len(parts) != 4 {
		return Question{}, false
	}
	a, errA := strconv.Atoi(parts[2])
	b, errB := strconv.Atoi(parts[3])
	if errA != nil || errB != nil {
		return Question{}, false
	}
	var answer int
	switch parts[1] {
	case "+":
		answer = a + b
	case "-":
		answer = a - b
	case "x":
		answer = a * b
	default:
		return Question{}, false
	}
	format := "What is %d %s %d?"
	if NormalizeLanguage(lang) == LanguagePortuguese {
		format = "Quanto é %d %s %d?"
	}
	q := Question{ID: id, Text: fmt.Sprintf(format, a, parts[1], b)}
	for i, v := range []int{answer, answer + 1, answer + 10, answer + 2} {
		q.Options[i] = strconv.Itoa(v)
	}
	return q, true
}

func randomQuestionID(level int) string {
	if rand.Intn(2) == 0 {
		var pool []string
		for _, line := range trivia {
			f := strings.SplitN(line, "|", 3)
			if f[0] == strconv.Itoa(level) {
				pool = append(pool, "t:"+f[1])
			}
		}
		return pool[rand.Intn(len(pool))]
	}
	switch level {
	case 1:
		a := rand.Intn(9) + 2
		return fmt.Sprintf("m:+:%d:%d", a, rand.Intn(9)+1)
	case 2:
		a, b := rand.Intn(80)+20, rand.Intn(19)+1
		return fmt.Sprintf("m:%s:%d:%d", []string{"+", "-"}[rand.Intn(2)], a, b)
	default:
		return fmt.Sprintf("m:x:%d:%d", rand.Intn(10)+3, rand.Intn(10)+3)
	}
}

// Learner remembers how a player is doing so questions get harder or easier.
type Learner struct {
	Level  int      `json:"level"`
	Streak int      `json:"streak"` // right answers in a row; negative counts wrong ones
	Missed []string `json:"missed"`
}

// Next picks a missed question half of the time, otherwise a new one at the player's level.
func (l *Learner) Next() string {
	if l.Level < 1 || l.Level > 3 {
		l.Level = 1
	}
	if len(l.Missed) > 0 && rand.Intn(2) == 0 {
		return l.Missed[rand.Intn(len(l.Missed))]
	}
	return randomQuestionID(l.Level)
}

// Record moves up after three right in a row and down after two wrong.
func (l *Learner) Record(id string, right bool) {
	var missed []string
	for _, m := range l.Missed {
		if m != id {
			missed = append(missed, m)
		}
	}
	if right {
		l.Streak = max(l.Streak, 0) + 1
		if l.Streak >= 3 {
			l.Level, l.Streak = min(l.Level+1, 3), 0
		}
	} else {
		l.Streak = min(l.Streak, 0) - 1
		if l.Streak <= -2 {
			l.Level, l.Streak = max(l.Level-1, 1), 0
		}
		missed = append(missed, id)
		if len(missed) > 10 {
			missed = missed[1:]
		}
	}
	l.Missed = missed
}

func (s *Store) LoadLearner(slot int) Learner {
	l := Learner{Level: 1}
	if raw, err := s.GetSetting(fmt.Sprintf("learn:%d", slot)); err == nil && raw != "" {
		_ = json.Unmarshal([]byte(raw), &l)
	}
	return l
}

func (s *Store) SaveLearner(slot int, l Learner) error {
	query, err := learnerSQL(slot, l)
	if err != nil {
		return err
	}
	return s.execSQL(query)
}

func learnerSQL(slot int, l Learner) (string, error) {
	data, err := json.Marshal(l)
	if err != nil {
		return "", err
	}
	return settingSQL(fmt.Sprintf("learn:%d", slot), string(data)), nil
}

// ForgetLearner clears the quiz history of a slot, for a new character.
func (s *Store) ForgetLearner(slot int) error {
	return s.DeleteSetting(fmt.Sprintf("learn:%d", slot))
}

// Shuffled turns a question into a challenge; order[i] is the canonical index of option i.
func (q Question) Shuffled() (EducationalChallenge, []int) {
	order := rand.Perm(4)
	c := EducationalChallenge{Question: q.Text, CorrectAnswer: q.Options[0]}
	for i, canonical := range order {
		c.Options = append(c.Options, q.Options[canonical])
		if canonical == 0 {
			c.CorrectIndex = i
		}
	}
	return c, order
}
