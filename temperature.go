package main

import (
	"context"
	"fmt"
	"reflect"
	"time"

	"github.com/rabidaudio/api/env"
	"github.com/rabidaudio/inshrimpentation/database"
	"github.com/rabidaudio/inshrimpentation/ds18b20"
	"github.com/rabidaudio/inshrimpentation/logger"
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
	v, err := Temperature()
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

// Temperature connects to the DS18B20 via 1-wire
// protocol and returns a temperature in Celsius
// with a resolution of 12-bits (0.0625C steps).
func Temperature() (float64, error) {
	if !env.IsProd() {
		return 20.1, nil // mock data
	}

	sensors, err := ds18b20.List()
	if err != nil {
		return 0, err
	}
	if len(sensors) == 0 {
		return 0, fmt.Errorf("no temperature sensor detected")
	}
	if len(sensors) > 1 {
		logger.Warn("more than one temp sensor found. using %v\n", sensors[0])
	}
	return sensors[0].Read()
}
