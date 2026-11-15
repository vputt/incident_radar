// Package stats накапливает и формирует статистику по записям лога
package stats

import (
	"incidentradar/internal/nginx"
	"math/big"
)

// Aggregator накапливает данные без сохранения всех записей лога
type Aggregator struct {
	totalRequests   uint64
	responseCodes   map[int]uint64
	resourceCounts  map[string]uint64
	responseSizeSum big.Int
	maxResponseSize uint64
	percentiles     percentileCalculator
}

// NewAggregator создает пустой накопитель статистики
func NewAggregator() *Aggregator {
	return &Aggregator{
		responseCodes:  make(map[int]uint64),
		resourceCounts: make(map[string]uint64),
		percentiles:    newNearestRank(),
	}
}

// Add учитывает одну корректную запись прошедшую фильтрацию
func (a *Aggregator) Add(record nginx.LogRecord) {
	a.totalRequests++
	a.responseCodes[record.Status]++
	a.resourceCounts[record.Resource]++
	var responseSize big.Int
	responseSize.SetUint64(record.ResponseSize)
	a.responseSizeSum.Add(&a.responseSizeSum, &responseSize)
	a.maxResponseSize = max(a.maxResponseSize, record.ResponseSize)
	a.percentiles.Add(record.ResponseSize)
}
