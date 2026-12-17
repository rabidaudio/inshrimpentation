package gni

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestDayOfYear(t *testing.T) {
	// non-leap year
	assert.Equal(t, 1, dayOfYear(time.Date(2026, 1, 1, 12, 0, 0, 0, time.Local)))
	assert.Equal(t, 31+28, dayOfYear(time.Date(2026, 2, 28, 12, 0, 0, 0, time.Local)))
	assert.Equal(t, 31+29+1, dayOfYear(time.Date(2026, 3, 1, 12, 0, 0, 0, time.Local))) // skip leap day
	assert.Equal(t, 351, dayOfYear(time.Date(2026, 12, 16, 12, 0, 0, 0, time.Local)))

	// leap year
	assert.Equal(t, 1, dayOfYear(time.Date(2024, 1, 1, 12, 0, 0, 0, time.Local)))
	assert.Equal(t, 31+28, dayOfYear(time.Date(2024, 2, 28, 12, 0, 0, 0, time.Local)))
	assert.Equal(t, 31+29, dayOfYear(time.Date(2024, 2, 29, 12, 0, 0, 0, time.Local)))
	assert.Equal(t, 31+29+1, dayOfYear(time.Date(2024, 3, 1, 12, 0, 0, 0, time.Local)))
	assert.Equal(t, 351, dayOfYear(time.Date(2024, 12, 16, 12, 0, 0, 0, time.Local)))

	assert.Equal(t, 1, dayOfYear(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))) // operates in relative time, not absolute
}

func TestAt(t *testing.T) {
	ir, err := Default()
	assert.NoError(t, err)

	assert.Equal(t, float64(0), ir.At(time.Date(2026, 1, 1, 0, 0, 0, 0, time.Local)))
	assert.Equal(t, float64(97), ir.At(time.Date(2026, 1, 1, 13, 30, 0, 0, time.UTC)))  // 13:30 UTC
	assert.Equal(t, float64(97), ir.At(time.Date(2026, 1, 1, 8, 30, 0, 0, time.Local))) // ... which is 8:30 local

	assert.Equal(t, float64(97.0+(263.0-97.0)/2), ir.At(time.Date(2026, 1, 1, 9, 0, 0, 0, time.Local)))

	assert.InDelta(t, float64(472), ir.At(time.Date(2026, 12, 16, 14, 20, 0, 0, time.Local)), 5)

	// roll over to new year
	assert.InDelta(t, float64(0), ir.At(time.Date(2026, 12, 31, 23, 59, 0, 0, time.Local)), 5)
	assert.InDelta(t, float64(0), ir.At(time.Date(2026, 12, 31, 23, 59, 0, 0, time.UTC)), 5)

	// leap year
	assert.NotEqual(t,
		ir.At(time.Date(2024, 2, 28, 14, 30, 0, 0, time.Local)),
		ir.At(time.Date(2024, 2, 29, 14, 30, 0, 0, time.Local)))
}
