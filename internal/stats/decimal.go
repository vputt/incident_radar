package stats

import (
	"fmt"
	"strconv"
	"strings"
)

// Decimal хранит неотрицательное число с точностью до сотых без float64
// Нулевое значение соответствует числу 0
type Decimal struct {
	whole      uint64
	hundredths uint8
}

// NewDecimal создает число из целой части и сотых в диапазоне от 0 до 99
func NewDecimal(whole uint64, hundredths uint8) (Decimal, error) {
	if hundredths >= 100 {
		return Decimal{}, fmt.Errorf("hundredths must be between 0 and 99, got %d", hundredths)
	}

	return Decimal{whole: whole, hundredths: hundredths}, nil
}

// String возвращает точное десятичное представление без лишних нулей
func (d Decimal) String() string {
	if d.hundredths == 0 {
		return strconv.FormatUint(d.whole, 10)
	}

	return strings.TrimRight(d.FixedString(), "0")
}

// FixedString возвращает число с двумя знаками после точки
func (d Decimal) FixedString() string {
	return fmt.Sprintf("%d.%02d", d.whole, d.hundredths)
}

// MarshalJSON записывает число без кавычек и без преобразования во float64
func (d Decimal) MarshalJSON() ([]byte, error) {
	return []byte(d.String()), nil
}
