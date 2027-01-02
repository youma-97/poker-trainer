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
		{
			name:  "ストレート",
			cards: [5]Card{{9, Spades}, {8, Hearts}, {7, Clubs}, {6, Diamonds}, {5, Spades}},
			want:  Straight,
		},
		{
			name:  "ストレート（A-2-3-4-5）",
			cards: [5]Card{{Ace, Spades}, {2, Hearts}, {3, Clubs}, {4, Diamonds}, {5, Spades}},
			want:  Straight,
		},
		{
			name:  "Aをまたぐ並びはストレートではない（Q-K-A-2-3）",
			cards: [5]Card{{Queen, Spades}, {King, Hearts}, {Ace, Clubs}, {2, Diamonds}, {3, Spades}},
			want:  HighCard,
		},
		{
			name:  "ストレートフラッシュ",
			cards: [5]Card{{9, Hearts}, {8, Hearts}, {7, Hearts}, {6, Hearts}, {5, Hearts}},
			want:  StraightFlush,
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
