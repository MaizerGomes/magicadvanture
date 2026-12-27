package game

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFamilyHidesStrangersFromAnOldServer(t *testing.T) {
	said := 0
	confirms := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/say" {
			said++
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"family": confirms, "players": []map[string]string{{"name": "Stranger 1", "room": "village"}}})
	}))
	defer server.Close()
	o := &OnlineService{base: server.URL, client: server.Client()}
	code, err := NewFamilyCode()
	if err != nil || o.SetFamily(strings.ToLower(code)) != nil || o.Family() != code {
		t.Fatal("a new code must be accepted", code, err)
	}
	gs := hero("village")
	if state, _ := o.Beat(gs); len(state.Players) != 0 {
		t.Fatal("strangers shown", state.Players)
	}
	if o.Say(gs, 0) == nil || said != 0 {
		t.Fatal("spoke to strangers")
	}
	confirms = true
	if state, _ := o.Beat(gs); len(state.Players) != 1 {
		t.Fatal("family not shown")
	}
	if o.Say(gs, 0) != nil || said != 1 {
		t.Fatal("could not speak to the family")
	}
	if o.SetFamily("dante") == nil || o.SetFamily("ABCD1234") == nil {
		t.Fatal("a weak code was accepted")
	}
}
