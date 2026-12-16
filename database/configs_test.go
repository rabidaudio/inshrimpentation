package database_test

import (
	"testing"
	"time"

	"github.com/rabidaudio/inshrimpentation/database"
	"github.com/rabidaudio/inshrimpentation/tasks"
	"github.com/stretchr/testify/assert"
)

func TestConfigs(t *testing.T) {
	db := database.GetTestDB(t)

	err := db.SetInterval(t.Context(), string(database.WaterLevel), 1*time.Hour)
	assert.NoError(t, err)

	res1, err := db.GetConfigs(t.Context())
	assert.NoError(t, err)
	assert.Equal(t, 1, len(res1))
	c1 := res1[0]
	assert.Equal(t, string(database.WaterLevel), c1.Type)
	assert.Equal(t, 1*time.Hour, c1.Interval)
	assert.Equal(t, time.UnixMilli(0), c1.LastCompleted)
	assert.Equal(t, tasks.WaterLevelOptions{}, c1.Options, "should the zero value")
	assert.True(t, c1.Enabled)

	err = db.SetConfigOptions(t.Context(), string(database.WaterLevel), tasks.WaterLevelOptions{
		LowLevel: 2.5,
	})
	assert.NoError(t, err)

	res2, err := db.GetConfigs(t.Context())
	assert.Equal(t, 1, len(res2))
	c2 := res2[0]
	assert.Equal(t, string(database.WaterLevel), c2.Type)
	assert.Equal(t, float32(2.5), c2.Options.(tasks.WaterLevelOptions).LowLevel)

	tt := time.Unix(1795107960, 0)
	err = db.TrackRun(t.Context(), string(database.WaterLevel), tt)
	assert.NoError(t, err)

	res3, err := db.GetConfigs(t.Context())
	assert.Equal(t, 1, len(res3))
	c3 := res3[0]
	assert.Equal(t, string(database.WaterLevel), c3.Type)
	assert.Equal(t, tt, c3.LastCompleted)

	err = db.SetConfigEnabled(t.Context(), string(database.WaterLevel), false)
	assert.NoError(t, err)

	res4, err := db.GetConfigs(t.Context())
	assert.Equal(t, 1, len(res4))
	c4 := res4[0]
	assert.Equal(t, string(database.WaterLevel), c4.Type)
	assert.False(t, c4.Enabled)
}
