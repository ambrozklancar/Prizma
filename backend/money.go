package main

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
)

// Money is an exact amount in cents. Sums, balances and comparisons therefore
// never collect the rounding errors of binary floating point. JSON and MySQL
// keep using a plain decimal number (12.50).
type Money int64

const maxMoney = 1e14 // whole units, the range of DECIMAL(16,2)

var errInvalidMoney = errors.New("znesek ni veljavno število")

// moneyFromFloat rounds a computed value to cents. Text goes through parseMoney.
func moneyFromFloat(value float64) Money { return Money(math.Round(value * 100)) }

func (m Money) Float() float64 { return float64(m) / 100 }

func (m Money) Abs() Money {
	if m < 0 {
		return -m
	}
	return m
}

func (m Money) String() string {
	sign := ""
	if m < 0 {
		sign = "-"
	}
	value := m.Abs()
	return fmt.Sprintf("%s%d.%02d", sign, int64(value)/100, int64(value)%100)
}

// parseMoney reads a decimal number with a dot. Digits after the second decimal
// place are rounded half away from zero, the same as MySQL does for DECIMAL.
func parseMoney(text string) (Money, error) {
	text = strings.TrimSpace(text)
	if text == "" || len(text) > 60 {
		return 0, errInvalidMoney
	}
	if strings.ContainsAny(text, "eE") {
		// Exponents come only from floating point numbers. A huge exponent must not
		// reach big.Rat, which would try to allocate all its digits.
		value, err := strconv.ParseFloat(text, 64)
		if err != nil || math.Abs(value) >= maxMoney {
			return 0, errInvalidMoney
		}
		return moneyFromFloat(value), nil
	}
	if strings.Trim(text, "+-.0123456789") != "" {
		return 0, errInvalidMoney
	}
	value, ok := new(big.Rat).SetString(text)
	if !ok {
		return 0, errInvalidMoney
	}
	negative := value.Sign() < 0
	value.Abs(value).Mul(value, big.NewRat(100, 1)).Add(value, big.NewRat(1, 2))
	cents := new(big.Int).Quo(value.Num(), value.Denom())
	if !cents.IsInt64() || cents.Int64() >= maxMoney*100 {
		return 0, errInvalidMoney
	}
	if negative {
		return -Money(cents.Int64()), nil
	}
	return Money(cents.Int64()), nil
}

func (m Money) MarshalJSON() ([]byte, error) { return []byte(m.String()), nil }

func (m *Money) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}
	value, err := parseMoney(string(data))
	if err != nil {
		return err
	}
	*m = value
	return nil
}

// Value and Scan pass DECIMAL columns as text, so MySQL never sees a float.
func (m Money) Value() (driver.Value, error) { return m.String(), nil }

func (m *Money) Scan(source any) error {
	var text string
	switch value := source.(type) {
	case []byte:
		text = string(value)
	case string:
		text = value
	case int64:
		text = strconv.FormatInt(value, 10)
	case float64:
		*m = moneyFromFloat(value)
		return nil
	case nil:
		*m = 0
		return nil
	default:
		return fmt.Errorf("unsupported money type %T", source)
	}
	value, err := parseMoney(text)
	if err != nil {
		return err
	}
	*m = value
	return nil
}
