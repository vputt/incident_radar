package stats

// percentileCalculator накапливает размеры ответов и вычисляет p95
type percentileCalculator interface {
	Add(value uint64)
	P95() Decimal
}
