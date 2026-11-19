package stats

import "slices"

// nearestRank вычисляет точный p95 по таблице частот размеров
type nearestRank struct {
	total  uint64
	counts map[uint64]uint64
}

func newNearestRank() *nearestRank {
	return &nearestRank{
		counts: make(map[uint64]uint64),
	}
}

func (n *nearestRank) Add(value uint64) {
	n.total++
	n.counts[value]++
}

func (n *nearestRank) P95() Decimal {
	if n.total == 0 {
		return Decimal{}
	}

	values := make([]uint64, 0, len(n.counts))
	for value := range n.counts {
		values = append(values, value)
	}
	slices.Sort(values)

	rank := n.total - n.total/20
	var cumulative uint64
	for _, value := range values {
		cumulative += n.counts[value]
		if cumulative >= rank {
			return Decimal{whole: value}
		}
	}

	return Decimal{}
}
