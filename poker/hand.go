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

	pairs := 0     // ペアの組数
	three := false // 3枚組があるか
	four := false

	for _, n := range counts {
		if n == 2 {
			pairs++
		}
		if n == 3 {
			three = true
		}
		if n == 4 {
			four = true
		}
	}

	if four {
		return FourOfAKind
	} else if three && pairs == 1 {
		return FullHouse
	} else if three {
		return ThreeOfAKind
	} else if pairs == 2 {
		return TwoPair
	} else if pairs == 1 {
		return OnePair
	} else {
		return HighCard
	}
}
