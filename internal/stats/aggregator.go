// Package stats накапливает и формирует статистику по записям лога
package stats

import (
	"incidentradar/internal/nginx"
	"math/big"
	"strings"
	"time"
)

// Aggregator накапливает данные без сохранения всех записей лога
type Aggregator struct {
	totalRequests       uint64
	responseCodes       map[int]uint64
	resourceCounts      map[string]uint64
	responseSizeSum     big.Int
	responseSizeScratch big.Int
	maxResponseSize     uint64
	percentiles         percentileCalculator
	protocols           map[string]struct{}
	weekdayCounts       [7]uint64
}

// NewAggregator создает пустой накопитель статистики
func NewAggregator() *Aggregator {
	return &Aggregator{
		responseCodes:  make(map[int]uint64),
		resourceCounts: make(map[string]uint64),
		protocols:      make(map[string]struct{}),
		percentiles:    newNearestRank(),
	}
}

// Add учитывает одну корректную запись прошедшую фильтрацию
func (a *Aggregator) Add(record nginx.LogRecord) {
	a.totalRequests++
	a.responseCodes[record.Status]++
	// Копируем сохраняемый ресурс, чтобы ключ map не удерживал всю исходную строку
	a.resourceCounts[strings.Clone(record.Resource)]++
	a.responseSizeScratch.SetUint64(record.ResponseSize)
	a.responseSizeSum.Add(&a.responseSizeSum, &a.responseSizeScratch)
	a.maxResponseSize = max(a.maxResponseSize, record.ResponseSize)
	a.percentiles.Add(record.ResponseSize)
	if _, exists := a.protocols[record.Protocol]; record.Protocol != "" && !exists {
		a.protocols[strings.Clone(record.Protocol)] = struct{}{}
	}
	weekdayIndex := (int(record.Timestamp.Weekday()) - int(time.Monday) + 7) % 7
	a.weekdayCounts[weekdayIndex]++
}
