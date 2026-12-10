package instruments

import (
	"math"
	"sync"

	"github.com/peergum/go-rpio/v5"
)

const frequency = math.MaxUint16

type Level uint16

const LevelOn Level = math.MaxUint16
const LevelOff Level = 0

type Levels struct {
	White, Blue Level
}

func FloatToLevel(f float32) Level {
	if f < 0 {
		f = 0
	}
	if f > 1.0 {
		f = 1.0
	}
	return Level(f * float32(LevelOn))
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
	level Level
}

func (l *light) GetLevel() Level {
	return l.level
}

func (l *light) SetLevel(level Level) error {
	if level == l.level {
		return nil
	}
	l.level = level
	rpio.SetDutyCycleWithPwmMode(l.pin, uint32(level), frequency, rpio.Balanced)
	return nil
}

type Lighting struct {
	sync.Mutex

	initalized  bool
	white, blue light
}

func (l *Lighting) GetLevels() (Levels, error) {
	if err := l.init(); err != nil {
		return Levels{}, err
	}
	return Levels{White: l.white.level, Blue: l.blue.level}, nil
}

func (l *Lighting) SetLevels(levels Levels, holdLock bool) error {
	if err := l.init(); err != nil {
		return err
	}
	l.Lock()
	if !holdLock {
		defer l.Unlock()
	}

	return l.set(levels.White, levels.Blue)
}

func (l *Lighting) Close() error {
	return rpio.Close()
}

func (l *Lighting) init() error {
	l.Lock()
	defer l.Unlock()
	if l.initalized {
		return nil
	}

	if err := rpio.Open(); err != nil {
		return err
	}

	l.set(0, 0)
	l.initalized = true
	return nil
}

func (l *Lighting) set(w, b Level) error {
	if err := l.white.SetLevel(w); err != nil {
		return err
	}
	return l.blue.SetLevel(b)
}
