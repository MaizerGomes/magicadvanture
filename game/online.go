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
	client *http.Client
}

type OnlinePlayer struct {
	Name string `json:"name"`
	Room string `json:"room"`
}

type RoomMessage struct {
	Name   string `json:"name"`
	Phrase int    `json:"phrase"`
}

type RoomState struct {
	Week     string         `json:"week"`
	You      string         `json:"you"` // the name other players see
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

	o := &OnlineService{base: base, secret: secret, client: &http.Client{Timeout: 3 * time.Second}}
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
	err := o.call("POST", "/v1/beat", map[string]any{"name": gs.PlayerName, "room": gs.CurrentRoomID}, &state)
	return state, err
}

func (o *OnlineService) Say(gs *GameState, phrase int) error {
	return o.call("POST", "/v1/say", map[string]any{"name": gs.PlayerName, "room": gs.CurrentRoomID, "phrase": phrase}, nil)
}

func (o *OnlineService) Leaderboard() (Leaderboard, error) {
	var board Leaderboard
	err := o.call("GET", "/v1/scores", nil, &board)
	return board, err
}

func (o *OnlineService) AddScore(gs *GameState) error {
	return o.call("POST", "/v1/score", map[string]any{"name": gs.PlayerName}, nil)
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
