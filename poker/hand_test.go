package poker

import "testing"

func TestEvaluate(t *testing.T) {
	tests := []struct {
		name  string
		cards [5]Card
		want  HandRank
	}{
		{
			name:  "ハイカード",
			cards: [5]Card{{Ace, Spades}, {King, Hearts}, {9, Clubs}, {5, Diamonds}, {2, Spades}},
			want:  HighCard,
		},
		{
			name:  "ワンペア",
			cards: [5]Card{{Ace, Spades}, {Ace, Hearts}, {9, Clubs}, {5, Diamonds}, {2, Spades}},
			want:  OnePair,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Evaluate(tt.cards); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
