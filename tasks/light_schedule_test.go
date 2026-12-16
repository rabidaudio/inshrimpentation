package tasks

import (
	"testing"
	"time"
)

func mustParseDuration(d string) time.Duration {
	v, err := time.ParseDuration(d)
	if err != nil {
		panic(err)
	}
	return v
}

func TestLightSchedule(t *testing.T) {
	llc := []LightingConfig{
		// Morning
		// LightingConfig{
		// 	At:         mustParseDuration("10h"),
		// 	Transition: mustParseDuration("1h"),
		// 	Easing:     EasingLinear,
		// 	Inverted:   false,
		// 	Levels:     LightLevels{Blue: 1, White: 1},
		// },
		LightingConfig{
			At:         mustParseDuration("20h"),
			Transition: mustParseDuration("1h"),
			Easing:     EasingSmoothstep,
			Inverted:   true,
			Levels:     LightLevels{Blue: 0.2, White: 0},
		},
	}

	// every 1 minute
	for i := range 24 * 60 {
		tt := atMidnight(time.Now()).Add(time.Minute * time.Duration(i))
		v := computeLevelAt(llc, tt)
		t.Logf("%v\t%v\t%v\n", tt.Format(time.RFC822Z), v.Blue, v.White)
	}
}
