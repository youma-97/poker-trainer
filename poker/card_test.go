package poker

import "testing"

func TestCardString(t *testing.T) {
	tests := []struct {
		card Card
		want string
	}{
		{Card{Rank: Ace, Suit: Spades}, "As"},
		{Card{Rank: 10, Suit: Hearts}, "Th"},
		{Card{Rank: 2, Suit: Clubs}, "2c"},
		{Card{Rank: Queen, Suit: Diamonds}, "Qd"},
	}
	for _, tt := range tests {
		if got := tt.card.String(); got != tt.want {
			t.Errorf("got %q, want %q", got, tt.want)
		}
	}
}
