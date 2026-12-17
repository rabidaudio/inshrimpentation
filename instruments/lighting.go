package instruments

import (
	"math"
	"sync"

	"github.com/peergum/go-rpio/v5"
	"github.com/rabidaudio/api/env"
)

const frequency = math.MaxUint16

type LightLevel uint16

const LevelOn LightLevel = math.MaxUint16

type LightLevels struct {
	White, Blue LightLevel
}

func FloatToLevel(f float64) LightLevel {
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

func (l *Lighting) GetLevels() (LightLevels, error) {
	return LightLevels{White: l.white.level, Blue: l.blue.level}, nil
}

type ReleaseFn func()
type SetFn func(levels LightLevels) error

func (l *Lighting) Acquire() (SetFn, ReleaseFn) {
	l.lock.Lock()

	rfn := l.lock.Unlock
	setfn := func(ll LightLevels) error {
		return l.set(ll.White, ll.Blue)
	}
	return setfn, rfn
}

func (l *Lighting) SetLevels(levels LightLevels) error {
	l.lock.Lock()
	defer l.lock.Unlock()

	return l.set(levels.White, levels.Blue)
}

func (l *Lighting) set(w, b LightLevel) error {
	if err := l.white.SetLevel(w); err != nil {
		return err
	}
	return l.blue.SetLevel(b)
}
