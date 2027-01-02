package poker

// Suit はカードのマーク。
type Suit int

const (
	Clubs Suit = iota
	Diamonds
	Hearts
	Spades
)

// Rank はカードの数字。2〜14（Aceが14）。
type Rank int

const (
	Jack  Rank = 11
	Queen Rank = 12
	King  Rank = 13
	Ace   Rank = 14
)

// Card はカード1枚。
type Card struct {
	Rank Rank
	Suit Suit
}

// String は "As" や "Th" のような2文字表記を返す。
func (c Card) String() string {
	return string("23456789TJQKA"[c.Rank-2]) + string("cdhs"[c.Suit])
}
