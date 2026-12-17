package main

import (
	"context"
	"fmt"
	"math"
	"reflect"
	"sync"
	"time"

	"github.com/peergum/go-rpio/v5"
	"github.com/rabidaudio/api/env"
	"github.com/rabidaudio/inshrimpentation/database"
	"github.com/rabidaudio/inshrimpentation/gni"
	"github.com/rabidaudio/inshrimpentation/logger"
)

const peakBrightnessWatts = float64(5 * 1) // 5V @ 1A
const tankAreaM2 = float64(.17 * .21)      // 17cm*21cm
const peakIrradiance = peakBrightnessWatts / tankAreaM2

const frequency = math.MaxUint16

type LightLevel uint16

const LevelOn LightLevel = math.MaxUint16

// the levels for each channel in % (i.e. 0 to 1 or 100%)
type LightLevels struct {
	White float64 `yaml:"white" json:"white"`
	Blue  float64 `yaml:"blue" json:"blue"`
}

type LightingConfig struct {
	// scale the computed irradiance by this before applying
	ScaleFactor float64 `yaml:"scale_factor" json:"scale_factor"`
	// When irradiance is zero, use these levels intead
	MinLevels LightLevels `yaml:"min_levels" json:"min_levels"`
}

// global instance
var lightIr *gni.Irradiance

func init() {
	database.RegisterOptionType(string(AmbientLighting), reflect.TypeOf(LightingConfig{}))
}

func setAmbientLighting(ctx context.Context, opts any) ([]*database.Measurement, *database.Alert, error) {
	pops, ok := opts.(LightingConfig)
	if !ok {
		return nil, nil, fmt.Errorf("invalid opts: %v", opts)
	}
	now := time.Now()
	w, b, err := ComputeLightLevel(now, &pops)
	if err != nil {
		return nil, nil, err
	}
	logger.Infoc(ctx, "setting lighting to white=%v blue=%v", w, b)
	err = Lights().SetLevels(w, b)
	return nil, nil, err
}

func ComputeLightLevel(t time.Time, conf *LightingConfig) (w, b LightLevel, err error) {
	if lightIr == nil {
		// lazy init
		ir, err := gni.Default()
		if err != nil {
			return 0, 0, err
		}
		lightIr = ir
	}

	ir := lightIr.At(t) // the irradiance in W/m^2
	if conf.ScaleFactor > 0 {
		ir *= conf.ScaleFactor
	}
	w = floatToLevel(ir / peakIrradiance)
	b = w
	minw, minb := floatToLevel(conf.MinLevels.White), floatToLevel(conf.MinLevels.Blue)
	if b < minb {
		b = minb
	}
	if w < minw {
		w = minw
	}
	return w, b, nil
}

func floatToLevel(f float64) LightLevel {
	if f < 0 {
		f = 0
	}
	if f > 1.0 {
		f = 1.0
	}
	return LightLevel(f * float64(LevelOn))
}

var lightsInstance = Lighting{
	white: light{
		pin: rpio.Pin(12),
	},
	blue: light{
		pin: rpio.Pin(13),
	},
}

func Lights() *Lighting {
	return &lightsInstance
}

type light struct {
	pin   rpio.Pin
	level LightLevel
}

func (l *light) GetLevel() LightLevel {
	return l.level
}

func (l *light) SetLevel(level LightLevel) error {
	if level == l.level {
		return nil
	}
	l.level = level
	if env.IsProd() {
		rpio.SetDutyCycleWithPwmMode(l.pin, uint32(level), frequency, rpio.MarkSpace)
	}
	return nil
}

type Lighting struct {
	lock        sync.Mutex
	white, blue light
}

func (l *Lighting) GetLevels() (white LightLevel, blue LightLevel, err error) {
	return l.white.level, l.blue.level, nil
}

type ReleaseFn func()
type SetFn func(w, b LightLevel) error

func (l *Lighting) Acquire() (SetFn, ReleaseFn) {
	l.lock.Lock()
	return l.set, l.lock.Unlock
}

func (l *Lighting) SetLevels(white LightLevel, blue LightLevel) error {
	l.lock.Lock()
	defer l.lock.Unlock()

	return l.set(white, blue)
}

func (l *Lighting) set(w, b LightLevel) error {
	if err := l.white.SetLevel(w); err != nil {
		return err
	}
	return l.blue.SetLevel(b)
}
