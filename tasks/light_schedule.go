package tasks

import (
	"context"
	"fmt"
	"math"
	"reflect"
	"time"

	"github.com/rabidaudio/inshrimpentation/database"
	"github.com/rabidaudio/inshrimpentation/instruments"
	"github.com/rabidaudio/inshrimpentation/logger"
)

// TODO: could potentially use a variable sunrise/sunset times
// using this algorithm https://gist.github.com/mrgame64/c82248df7c72d623eb80

type Easing string

const (
	EasingLinear     Easing = "linear"
	EasingSmoothstep Easing = "smooth"
)

type LightLevels struct {
	White float64 `yaml:"white"`
	Blue  float64 `yaml:"blue"`
}

type LightingConfig struct {
	At         time.Duration `yaml:"at"`
	Transition time.Duration `yaml:"transition"`
	Levels     LightLevels   `yaml:"levels"`
	Easing     Easing        `yaml:"easing"`
	Inverted   bool          `yaml:"inverted"`
}

func init() {
	database.RegisterOptionType(string(AmbientLighting), reflect.SliceOf(reflect.TypeOf(LightingConfig{})))
}

func setAmbientLighting(ctx context.Context, opts any) ([]*database.Measurement, *database.Alert, error) {
	pops, ok := opts.([]LightingConfig)
	if !ok {
		return nil, nil, fmt.Errorf("invalid opts: %v", opts)
	}
	now := time.Now()
	levels := computeLevelAt(pops, now)
	logger.Infoc(ctx, "setting lighting to white=%f blue=%f", levels.White, levels.Blue)
	l := instruments.Lighting{}
	err := l.SetLevels(instruments.LightLevels{
		Blue:  instruments.FloatToLevel(levels.Blue),
		White: instruments.FloatToLevel(levels.White),
	}, false)
	return nil, nil, err
}

func computeLevelAt(llc []LightingConfig, t time.Time) LightLevels {
	levels := LightLevels{Blue: 1, White: 1}
	for _, lc := range llc {
		cl := lc.computeLevelAt(t)
		levels.Blue *= cl.Blue
		levels.White *= cl.White
	}
	return levels
}

func (lc *LightingConfig) computeLevelAt(t time.Time) LightLevels {
	// here we operate on x units of nanoseconds since midnight
	// and y units of LightLevels

	tn := nanoOfDay(t)
	// easing function is 0-1 in x and y. We need to scale it horizontally
	// by Transition and vertically by Levels. We also need to offset it
	// by At-Transition/2 (so the middle of the transition happens at At),
	// and invert it if Inverted.
	// Thus if e(t) is our easing function,
	// l(t) = LightLevels* e(t/Transition - (At - Transition/2))
	trans := float64(lc.Transition.Nanoseconds()) // horz scale
	at := float64(lc.At.Nanoseconds()) - trans/2  // horz translate
	x := (tn - at) / trans
	if lc.Inverted {
		// instead of from 0x .. 1x
		// we need to go from 1 .. 1x (0+1)x ..
	}
	scale := lc.Easing.compute(x)

	return LightLevels{White: lc.Levels.White * scale, Blue: lc.Levels.Blue * scale}
}

func (e Easing) compute(t float64) float64 {
	// clamp to desired range
	if t <= 0 {
		return 0
	} else if t >= 1 {
		return 1
	}
	switch e {
	case EasingSmoothstep:
		// https://en.wikipedia.org/wiki/Smoothstep
		return 3*math.Pow(t, 2) - 2*math.Pow(t, 3)
	case EasingLinear:
		fallthrough
	default:
		return t // y=1*x+0
	}
}
