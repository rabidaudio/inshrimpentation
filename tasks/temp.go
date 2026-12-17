package tasks

import (
	"context"
	"fmt"
	"reflect"
	"time"

	"github.com/rabidaudio/inshrimpentation/database"
	"github.com/rabidaudio/inshrimpentation/instruments"
)

type TemperatureConfig struct {
	AlertRange [2]float64 `yaml:"alert_range" json:"alert_range"`
}

func init() {
	database.RegisterOptionType(string(database.Temperature), reflect.TypeOf(TemperatureConfig{}))
}

func measureTemperature(ctx context.Context, opts any) ([]*database.Measurement, *database.Alert, error) {
	pops, ok := opts.(TemperatureConfig)
	if !ok {
		return nil, nil, fmt.Errorf("invalid opts: %v", opts)
	}

	t := time.Now()
	v, err := instruments.Temperature()
	if err != nil {
		return nil, nil, err
	}
	m := database.Measurement{
		Time:  t,
		Type:  database.Temperature,
		Value: v,
	}

	var a *database.Alert
	if v < pops.AlertRange[0] || v >= pops.AlertRange[1] {
		a = &database.Alert{
			Type:       string(database.Temperature),
			Time:       time.Now(),
			Suppressed: false,
			Message:    fmt.Sprintf("Temperature out of nominal range: %v", m.Formatted()),
		}
	}
	return []*database.Measurement{&m}, a, nil
}
