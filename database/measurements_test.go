package database

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestMeasurements(t *testing.T) {
	db := GetTestDB(t)

	m := Measurement{
		Time:  time.Date(2026, 11, 1, 15, 00, 00, 00, time.UTC),
		Type:  WaterLevel,
		Value: 8.5,
	}

	err := db.Record(t.Context(), &m)
	assert.NoError(t, err)

	// read the measurements in that year
	mm, err := db.GetMeasurements(t.Context(), WaterLevel, [2]time.Time{
		time.Date(2026, 1, 1, 00, 00, 00, 00, time.UTC),
		time.Date(2027, 1, 1, 00, 00, 00, 00, time.UTC),
	}, nil)
	assert.NoError(t, err)
	assert.Equal(t, 1, len(mm))
	assert.EqualValues(t, m, *mm[0])

	// read measurements from the previous year and expect none
	mm2, err := db.GetMeasurements(t.Context(), WaterLevel, [2]time.Time{
		time.Date(2025, 1, 1, 00, 00, 00, 00, time.UTC),
		time.Date(2026, 1, 1, 00, 00, 00, 00, time.UTC),
	}, nil)
	assert.NoError(t, err)
	assert.Equal(t, 0, len(mm2))

	// paged measurements
	mm3, err := db.GetMeasurements(t.Context(), WaterLevel, [2]time.Time{
		time.UnixMilli(0),
		time.UnixMilli(math.MaxInt64),
	}, &PageReq{Limit: 1, Offset: 0})
	assert.NoError(t, err)
	assert.Equal(t, 1, len(mm3))
	assert.EqualValues(t, m, *mm3[0])
	mm4, err := db.GetMeasurements(t.Context(), WaterLevel, [2]time.Time{
		time.UnixMilli(0),
		time.UnixMilli(math.MaxInt64),
	}, &PageReq{Limit: 1, Offset: 1})
	assert.NoError(t, err)
	assert.Equal(t, 0, len(mm4))
}
