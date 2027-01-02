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
		{
			name:  "ツーペア",
			cards: [5]Card{{Ace, Spades}, {Ace, Hearts}, {9, Clubs}, {9, Diamonds}, {2, Spades}},
			want:  TwoPair,
		},
		{
			name:  "スリーカード",
			cards: [5]Card{{Ace, Spades}, {Ace, Hearts}, {Ace, Clubs}, {5, Diamonds}, {2, Spades}},
			want:  ThreeOfAKind,
		},
		{
			name:  "フルハウス",
			cards: [5]Card{{Ace, Spades}, {Ace, Hearts}, {Ace, Clubs}, {5, Diamonds}, {5, Spades}},
			want:  FullHouse,
		},
		{
			name:  "フォーカード",
			cards: [5]Card{{Ace, Spades}, {Ace, Hearts}, {Ace, Clubs}, {Ace, Diamonds}, {2, Spades}},
			want:  FourOfAKind,
		},
		{
			name:  "フラッシュ",
			cards: [5]Card{{Ace, Hearts}, {Jack, Hearts}, {9, Hearts}, {5, Hearts}, {2, Hearts}},
			want:  Flush,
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
