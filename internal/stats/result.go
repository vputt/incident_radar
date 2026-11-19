package stats

import (
	"cmp"
	"math/big"
	"slices"
	"time"
)

const topResourcesLimit = 10

// Result содержит готовую статистику по обработанным записям
type Result struct {
	TotalRequests     uint64
	ResponseSize      ResponseSizeStats
	Resources         []ResourceStats
	ResponseCodes     []ResponseCodeStats
	Protocols         []string
	RequestsByWeekday [7]WeekdayStats
}

// ResponseSizeStats содержит агрегированные размеры ответов
type ResponseSizeStats struct {
	Average Decimal
	Max     uint64
	P95     Decimal
}

// ResourceStats содержит количество запросов к ресурсу
type ResourceStats struct {
	Resource string
	Count    uint64
}

// ResponseCodeStats содержит количество ответов с HTTP-кодом
type ResponseCodeStats struct {
	Code  int
	Count uint64
}

// WeekdayStats содержит число запросов за день недели
type WeekdayStats struct {
	Weekday string
	Count   uint64
}

// Result формирует независимый итог из накопленной статистики
func (a *Aggregator) Result() Result {
	return Result{
		TotalRequests: a.totalRequests,
		ResponseSize: ResponseSizeStats{
			Average: averageResponseSize(&a.responseSizeSum, a.totalRequests),
			Max:     a.maxResponseSize,
			P95:     a.percentiles.P95(),
		},
		Resources:         topResources(a.resourceCounts),
		ResponseCodes:     responseCodeStats(a.responseCodes),
		Protocols:         protocolStats(a.protocols),
		RequestsByWeekday: weekdayStats(a.weekdayCounts),
	}
}

func averageResponseSize(sum *big.Int, count uint64) Decimal {
	if count == 0 {
		return Decimal{}
	}

	scaledSum := new(big.Int).Mul(sum, big.NewInt(100))
	divisor := new(big.Int).SetUint64(count)
	hundredths := new(big.Int)
	remainder := new(big.Int)
	hundredths.QuoRem(scaledSum, divisor, remainder)

	// остаток*2 >= делитель -> округление в большую сторону
	if remainder.Lsh(remainder, 1).Cmp(divisor) >= 0 {
		hundredths.Add(hundredths, big.NewInt(1))
	}

	var whole big.Int
	whole.QuoRem(hundredths, big.NewInt(100), remainder)

	// Среднее размеров uint64 не превышает максимальный исходный размер
	// #nosec G115 -- остаток от деления на 100 находится в диапазоне 0..99
	return Decimal{whole: whole.Uint64(), hundredths: uint8(remainder.Uint64())}
}

func responseCodeStats(counts map[int]uint64) []ResponseCodeStats {
	result := make([]ResponseCodeStats, 0, len(counts))
	for code, count := range counts {
		result = append(result, ResponseCodeStats{
			Code:  code,
			Count: count,
		})
	}

	slices.SortFunc(result, func(left, right ResponseCodeStats) int {
		return cmp.Compare(left.Code, right.Code)
	})

	return result
}

func topResources(counts map[string]uint64) []ResourceStats {
	result := make([]ResourceStats, 0, min(topResourcesLimit, len(counts)))
	if len(counts) <= topResourcesLimit {
		for resource, count := range counts {
			result = append(result, ResourceStats{
				Resource: resource,
				Count:    count,
			})
		}
		slices.SortFunc(result, compareResources)

		return result
	}

	worstIndex := 0
	for resource, count := range counts {
		candidate := ResourceStats{
			Resource: resource,
			Count:    count,
		}

		if len(result) < topResourcesLimit {
			result = append(result, candidate)
			if len(result) == topResourcesLimit {
				worstIndex = findWorstResource(result)
			}

			continue
		}

		if !resourceComesBefore(candidate, result[worstIndex]) {
			continue
		}

		result[worstIndex] = candidate
		worstIndex = findWorstResource(result)
	}

	slices.SortFunc(result, compareResources)

	return result
}

func findWorstResource(resources []ResourceStats) int {
	worstIndex := 0
	for index := 1; index < len(resources); index++ {
		if resourceComesBefore(resources[worstIndex], resources[index]) {
			worstIndex = index
		}
	}

	return worstIndex
}

func resourceComesBefore(left, right ResourceStats) bool {
	return compareResources(left, right) < 0
}

func compareResources(left, right ResourceStats) int {
	if left.Count != right.Count {
		return cmp.Compare(right.Count, left.Count)
	}

	return cmp.Compare(left.Resource, right.Resource)
}

func protocolStats(protocols map[string]struct{}) []string {
	result := make([]string, 0, len(protocols))

	for protocol := range protocols {
		result = append(result, protocol)
	}

	slices.Sort(result)
	return result
}

func weekdayStats(counts [7]uint64) [7]WeekdayStats {
	var result [7]WeekdayStats
	for index, count := range counts {
		weekday := time.Weekday((index + int(time.Monday)) % 7)
		result[index] = WeekdayStats{Weekday: weekday.String(), Count: count}
	}
	return result
}
