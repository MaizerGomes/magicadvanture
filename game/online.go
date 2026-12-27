package game

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// DefaultServerURL is the public game service (see server/). It is only an address: the game ships no secrets.
const DefaultServerURL = "https://magicadventure.ekutivasolutions.workers.dev"

const onlineSecretKey = "online_secret"

const familyKey = "family_code"

// familyAlphabet leaves out look-alikes; server/worker.js and the mobile app accept the same codes.
const familyAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

// chatPhrases are the only things one player can say to another. Keep the count in step with server/worker.js.
var chatPhrases = [][2]string{
	{"Hello!", "Olá!"},
	{"Follow me!", "Segue-me!"},
	{"Need help here!", "Preciso de ajuda aqui!"},
	{"Well done!", "Muito bem!"},
	{"Thank you!", "Obrigado!"},
	{"Good luck!", "Boa sorte!"},
	{"I found something!", "Encontrei uma coisa!"},
	{"See you later!", "Até logo!"},
}

type OnlineService struct {
	base   string
	secret string
	family string // empty: the public world
	store  *Store
	client *http.Client
}

type OnlinePlayer struct {
	Name string `json:"name"`
	Room string `json:"room"`
}

type RoomMessage struct {
	Name   string `json:"name"`
	Phrase int    `json:"phrase"`
	Room   string `json:"room"` // only in a family
}

type RoomState struct {
	Week     string         `json:"week"`
	You      string         `json:"you"`    // the name other players see
	Family   bool           `json:"family"` // the server kept this to the family
	Players  []OnlinePlayer `json:"players"`
	Messages []RoomMessage  `json:"messages"`
}

type Score struct {
	Name  string `json:"name"`
	Score int    `json:"score"`
}

type Leaderboard struct {
	Week   string  `json:"week"`
	Scores []Score `json:"scores"`
}

// InitOnline returns nil when the player turned online play off or the service cannot be reached.
func InitOnline(store *Store) *OnlineService {
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("MAGIC_ADVENTURE_SERVER")), "/")
	if base == "off" || store == nil {
		return nil
	}
	if base == "" {
		base = DefaultServerURL
	}

	secret, err := store.GetSetting(onlineSecretKey)
	if err != nil {
		return nil
	}
	if secret == "" {
		buf := make([]byte, 24)
		if _, err := rand.Read(buf); err != nil {
			return nil
		}
		secret = hex.EncodeToString(buf)
		if store.SetSetting(onlineSecretKey, secret) != nil {
			return nil
		}
	}

	family, err := store.GetSetting(familyKey)
	if err != nil { // never fall back to the public world when a family may be set
		return nil
	}
	o := &OnlineService{base: base, secret: secret, family: family, store: store, client: &http.Client{Timeout: 3 * time.Second}}
	if o.call("GET", "/v1/health", nil, nil) != nil {
		return nil
	}
	o.client.Timeout = 6 * time.Second
	return o
}

func (o *OnlineService) Enabled() bool { return o != nil }

func (o *OnlineService) call(method, path string, in, out any) error {
	if o == nil {
		return errors.New("online mode is unavailable")
	}
	var body io.Reader
	if in != nil {
		data, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, o.base+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Player", o.secret)
	if o.family != "" {
		req.Header.Set("X-Family", o.family)
	}

	resp, err := o.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		var failure struct {
			Error string `json:"error"`
		}
		_ = json.Unmarshal(data, &failure)
		return fmt.Errorf("server said %d %s", resp.StatusCode, failure.Error)
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(data, out)
}

// Beat says where the player is and returns who else is around.
func (o *OnlineService) Beat(gs *GameState) (RoomState, error) {
	var state RoomState
	err := o.call("POST", "/v1/beat", map[string]any{"room": gs.CurrentRoomID}, &state)
	// A server that does not know about families would answer with strangers: show none of them.
	if o != nil && o.family != "" && !state.Family {
		state.Players, state.Messages = nil, nil
	}
	return state, err
}

func (o *OnlineService) Say(gs *GameState, phrase int) error {
	if o != nil && o.family != "" {
		if state, err := o.Beat(gs); err != nil || !state.Family {
			return errors.New("the service cannot keep this in the family yet")
		}
	}
	return o.call("POST", "/v1/say", map[string]any{"room": gs.CurrentRoomID, "phrase": phrase}, nil)
}

func (o *OnlineService) Leaderboard() (Leaderboard, error) {
	var board Leaderboard
	err := o.call("GET", "/v1/scores", nil, &board)
	return board, err
}

func (o *OnlineService) AddScore(gs *GameState) error {
	return o.call("POST", "/v1/score", map[string]any{}, nil)
}

func (o *OnlineService) RecordAnswer(questionID string, choice int) error {
	return o.call("POST", "/v1/answer", map[string]any{"qid": questionID, "choice": choice}, nil)
}

// Audience counts how other players answered this question before.
func (o *OnlineService) Audience(questionID string) ([4]int, error) {
	var out struct {
		Votes [4]int `json:"votes"`
	}
	err := o.call("GET", "/v1/audience?qid="+url.QueryEscape(questionID), nil, &out)
	return out.Votes, err
}

func (o *OnlineService) AskWiseMan(gs *GameState, question string) (string, error) {
	var out struct {
		Reply string `json:"reply"`
	}
	err := o.call("POST", "/v1/wise", map[string]any{"question": question, "room": gs.CurrentRoomID, "lang": NormalizeLanguage(gs.Language)}, &out)
	if err == nil && out.Reply == "" {
		err = errors.New("the wise man stayed silent")
	}
	return out.Reply, err
}

// Family returns the family code, or "" in the public world.
func (o *OnlineService) Family() string {
	if o == nil {
		return ""
	}
	return o.family
}

// SetFamily joins a family by its code; "" goes back to the public world.
func (o *OnlineService) SetFamily(code string) error {
	code = strings.ToUpper(strings.TrimSpace(code))
	if code != "" && (len(code) != 8 || strings.Trim(code, familyAlphabet) != "") {
		return errors.New("a family code has 8 letters and numbers")
	}
	if o.store != nil {
		if err := o.store.SetSetting(familyKey, code); err != nil {
			return err
		}
	}
	o.family = code
	return nil
}

// NewFamilyCode makes a code nobody will guess.
func NewFamilyCode() (string, error) {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	for i, b := range buf {
		buf[i] = familyAlphabet[int(b)%len(familyAlphabet)] // 32 letters, so no bias
	}
	return string(buf), nil
}
