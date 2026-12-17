package main

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestSpanishGamesHaveEnglishClues(t *testing.T) {
	for _, name := range []string{"spanish_mid_term", "spanish_primary"} {
		t.Run(name, func(t *testing.T) {
			data, err := os.ReadFile("games/" + name + "-1.json")
			if err != nil {
				t.Fatal(err)
			}
			var game Game
			if err := json.Unmarshal(data, &game); err != nil {
				t.Fatal(err)
			}
			for _, round := range game.Rounds {
				for _, response := range round.Responses {
					if strings.TrimSpace(response.English) == "" {
						t.Errorf("round %d, answer %q has no English clue", round.Number, response.Answer)
					}
				}
				recorder := httptest.NewRecorder()
				index(recorder, httptest.NewRequest("GET", fmt.Sprintf("/%d", round.Number), nil), game)
				if got := strings.Count(recorder.Body.String(), `class="card-sizing clue-sizing"`); got != len(round.Responses) {
					t.Errorf("round %d: rendered %d clues for %d answers", round.Number, got, len(round.Responses))
				}
			}
		})
	}
}

func TestCardFrontClueAndRankFallback(t *testing.T) {
	tests := []struct {
		name     string
		response Response
		want     string
	}{
		{"English clue", Response{Rank: 1, English: "dog", Answer: "perro", Points: 30, Score: "30"}, `<span class="clue">dog</span>`},
		{"rank fallback", Response{Rank: 2, Answer: "answer", Points: 10, Score: "10"}, `<span class="rank">2</span>`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			game := Game{Rounds: []Round{{Number: 1, Responses: []Response{test.response}}}}
			recorder := httptest.NewRecorder()
			index(recorder, httptest.NewRequest("GET", "/1", nil), game)
			body := recorder.Body.String()
			front := fmt.Sprintf(`<div class="front">%s</div>`, test.want)
			if !strings.Contains(strings.Join(strings.Fields(body), ""), strings.Join(strings.Fields(front), "")) {
				t.Errorf("front missing %s", test.want)
			}
			if !strings.Contains(body, `<div class="answer">`+test.response.Answer+`</div>`) {
				t.Errorf("back missing answer %q", test.response.Answer)
			}
		})
	}
}
