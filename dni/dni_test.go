package dni

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestDayOfYear(t *testing.T) {
	// non-leap year
	assert.Equal(t, 1, dayOfYear(time.Date(2026, 1, 1, 12, 0, 0, 0, time.Local)))
	assert.Equal(t, 350, dayOfYear(time.Date(2026, 12, 16, 12, 0, 0, 0, time.Local)))

	// leap year
	assert.Equal(t, 1, dayOfYear(time.Date(2024, 1, 1, 12, 0, 0, 0, time.Local)))
	assert.Equal(t, 31+28, dayOfYear(time.Date(2024, 2, 28, 12, 0, 0, 0, time.Local)))
	assert.Equal(t, 31+28, dayOfYear(time.Date(2024, 2, 29, 12, 0, 0, 0, time.Local))) // treat leap day as day before
	assert.Equal(t, 350, dayOfYear(time.Date(2024, 12, 16, 12, 0, 0, 0, time.Local)))

	assert.Equal(t, 1, dayOfYear(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)))
}

func TestAt(t *testing.T) {
	ir, err := New()
	assert.NoError(t, err)

	assert.Equal(t, float64(0), ir.At(time.Date(2026, 1, 1, 0, 0, 0, 0, time.Local)))
	assert.Equal(t, float64(593), ir.At(time.Date(2026, 1, 1, 13, 30, 0, 0, time.Local)))
	assert.Equal(t, float64(707), ir.At(time.Date(2026, 1, 1, 14, 0, 0, 0, time.Local)))

	assert.InDelta(t, float64(770), ir.At(time.Date(2026, 12, 16, 14, 20, 0, 0, time.Local)), 5)

	// roll over to new year
	assert.InDelta(t, float64(0), ir.At(time.Date(2026, 12, 31, 23, 59, 0, 0, time.Local)), 5)

	// leap year
	assert.Equal(t,
		ir.At(time.Date(2024, 2, 28, 14, 30, 0, 0, time.Local)),
		ir.At(time.Date(2024, 2, 29, 14, 30, 0, 0, time.Local)))
}
