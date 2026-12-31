package poker

// HandRank は役の種類。値が大きいほど強い。
type HandRank int

const (
	HighCard HandRank = iota
	OnePair
	TwoPair
	ThreeOfAKind
	Straight
	Flush
	FullHouse
	FourOfAKind
	StraightFlush
)

// Evaluate は5枚のカードの役を返す。
func Evaluate(cards [5]Card) HandRank {
	counts := map[Rank]int{}
	for _, c := range cards {
		counts[c.Rank]++
	}

	for _, n := range counts {
		if n == 2 {
			return OnePair
		}
	}

	return HighCard
}
