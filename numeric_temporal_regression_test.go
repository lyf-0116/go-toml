package toml_test

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/pelletier/go-toml/v2"
	"github.com/pelletier/go-toml/v2/internal/assert"
)

// These regressions pin the exact decoding of the numeric and temporal shapes
// that appear in large configuration documents: long underscores, wide
// significands, and the three TOML datetime forms with nanosecond precision.

func TestNumericRegressionIntegersWithUnderscores(t *testing.T) {
	cases := map[string]int64{
		"1_2":                           12,
		"-1_2_3":                        -123,
		"+9_223_372_036_854_775_807":    math.MaxInt64,
		"-9_223_372_036_854_775_808":    math.MinInt64,
		"1_000_000_000_000_000_000":     1_000_000_000_000_000_000,
		"-1_000_000_000_000_000_000":    -1_000_000_000_000_000_000,
		"0x7fff_ffff_ffff_ffff":         math.MaxInt64,
		"0o777_777_777_777_777_777_777": math.MaxInt64,
		"0b111_1111_1111_1111_1111_1111_1111_1111_1111_1111_1111_1111_1111_1111_1111_1111": math.MaxInt64,
	}
	for input, want := range cases {
		t.Run(input, func(t *testing.T) {
			var got struct {
				V int64 `toml:"v"`
			}
			assert.NoError(t, toml.Unmarshal([]byte("v = "+input+"\n"), &got))
			assert.Equal(t, want, got.V)

			var generic map[string]interface{}
			assert.NoError(t, toml.Unmarshal([]byte("v = "+input+"\n"), &generic))
			assert.Equal(t, want, generic["v"].(int64))
		})
	}
}

func TestNumericRegressionWideFloats(t *testing.T) {
	cases := []string{
		"45.302308000000002",
		"-65.613616999999977",
		"1234567890123456789.1234567890123456789",
		"1_234_567_890.123_456_789_012_345_678_9",
		"3.141592653589793238462643383279",
		"-0.000000000000000000000123456789012345",
		"9007199254740993.0",
		"1e23",
		"1e-27",
		"1_2.3_4e-2_0",
	}
	for _, input := range cases {
		t.Run(input, func(t *testing.T) {
			clean := strings.ReplaceAll(input, "_", "")
			want, err := strconv.ParseFloat(clean, 64)
			assert.NoError(t, err)

			var got struct {
				V float64 `toml:"v"`
			}
			assert.NoError(t, toml.Unmarshal([]byte("v = "+input+"\n"), &got))
			assert.Equal(t, math.Float64bits(want), math.Float64bits(got.V))

			var generic map[string]interface{}
			assert.NoError(t, toml.Unmarshal([]byte("v = "+input+"\n"), &generic))
			assert.Equal(t, math.Float64bits(want), math.Float64bits(generic["v"].(float64)))
		})
	}
}

func TestNumericRegressionWideFloatsRandomized(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	for i := 0; i < 5000; i++ {
		before := rng.Intn(20) + 1
		after := rng.Intn(25) + 1
		var sb strings.Builder
		if rng.Intn(2) == 0 {
			sb.WriteByte('-')
		}
		for j := 0; j < before; j++ {
			if j == 0 {
				sb.WriteByte(byte('1' + rng.Intn(9)))
			} else {
				sb.WriteByte(byte('0' + rng.Intn(10)))
			}
			if rng.Intn(8) == 0 && j != before-1 {
				sb.WriteByte('_')
			}
		}
		sb.WriteByte('.')
		for j := 0; j < after; j++ {
			sb.WriteByte(byte('0' + rng.Intn(10)))
			if rng.Intn(8) == 0 && j != after-1 {
				sb.WriteByte('_')
			}
		}
		if rng.Intn(2) == 0 {
			sb.WriteByte('e')
			sb.WriteByte([]byte{'+', '-'}[rng.Intn(2)])
			sb.WriteString(strconv.Itoa(rng.Intn(250)))
		}
		input := sb.String()
		want, err := strconv.ParseFloat(strings.ReplaceAll(input, "_", ""), 64)
		assert.NoError(t, err)

		var got struct {
			V float64 `toml:"v"`
		}
		assert.NoError(t, toml.Unmarshal([]byte("v = "+input+"\n"), &got))
		if math.Float64bits(want) != math.Float64bits(got.V) {
			t.Fatalf("input %q: got %v, want %v", input, got.V, want)
		}
	}
}

func TestTemporalRegressionNanosecondAndOffset(t *testing.T) {
	type target struct {
		Offset time.Time          `toml:"offset"`
		Local  toml.LocalDateTime `toml:"local"`
		Date   toml.LocalDate     `toml:"date"`
		Time   toml.LocalTime     `toml:"time"`
	}

	doc := []byte(`
offset = 2024-01-01T23:30:00.123456789-07:00
local = 2024-01-01T23:30:00.123456789
date = 2024-01-01
time = 23:30:00.123456789
`)

	var got target
	assert.NoError(t, toml.Unmarshal(doc, &got))

	wantOffset := time.Date(2024, 1, 2, 6, 30, 0, 123456789, time.UTC)
	assert.Equal(t, wantOffset, got.Offset.UTC())
	assert.Equal(t, 2024, got.Local.Year)
	assert.Equal(t, 1, got.Local.Month)
	assert.Equal(t, 1, got.Local.Day)
	assert.Equal(t, 23, got.Local.Hour)
	assert.Equal(t, 30, got.Local.Minute)
	assert.Equal(t, 123456789, got.Local.Nanosecond)
	assert.Equal(t, toml.LocalDate{Year: 2024, Month: 1, Day: 1}, got.Date)
	assert.Equal(t, toml.LocalTime{Hour: 23, Minute: 30, Nanosecond: 123456789, Precision: 9}, got.Time)

	var asTime struct {
		Local time.Time `toml:"local"`
		Date  time.Time `toml:"date"`
	}
	assert.NoError(t, toml.Unmarshal([]byte("local = 2024-01-01T23:30:00.123456789\ndate = 2024-01-01\n"), &asTime))
	assert.Equal(t, time.Date(2024, 1, 1, 23, 30, 0, 123456789, time.Local), asTime.Local)
	assert.Equal(t, time.Date(2024, 1, 1, 0, 0, 0, 0, time.Local), asTime.Date)
}

func TestNumericRegressionOutOfRangeStillErrors(t *testing.T) {
	for _, input := range []string{
		"9_223_372_036_854_775_808",
		"-9_223_372_036_854_775_809",
		"1e400",
		"1_2.3e1_000",
	} {
		t.Run(input, func(t *testing.T) {
			var v map[string]interface{}
			err := toml.Unmarshal([]byte("v = "+input+"\n"), &v)
			assert.Error(t, err)
			if err != nil {
				// The public error contract is unchanged: callers can still
				// distinguish failures and inspect a DecodeError.
				assert.True(t, strings.Contains(fmt.Sprint(err), "toml:"))
			}
		})
	}
}
