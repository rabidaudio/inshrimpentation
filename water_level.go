package main

import (
	"context"
	"fmt"
	"reflect"
	"time"

	"github.com/rabidaudio/api/env"
	"github.com/rabidaudio/inshrimpentation/database"
)

type WaterLevelOptions struct {
	LowLevel    float32    `json:"low_level" yaml:"low_level"`
	Calibration [2]float64 `json:"calibration" yaml:"calibration"`
}

func init() {
	database.RegisterOptionType(string(database.WaterLevel), reflect.TypeOf(WaterLevelOptions{}))
}

func measureWaterLevel(ctx context.Context, opts any) ([]*database.Measurement, *database.Alert, error) {
	pops, ok := opts.(WaterLevelOptions)
	if !ok {
		return nil, nil, fmt.Errorf("unable to parse opts: %v", opts)
	}

	t := time.Now()
	v, err := WaterLevel(pops.Calibration)
	if err != nil {
		return nil, nil, err
	}
	m := database.Measurement{
		Time:  t,
		Type:  database.WaterLevel,
		Value: v,
	}
	var a *database.Alert
	limit := pops.LowLevel
	if limit != 0 && v < float64(limit) {
		a = &database.Alert{
			Type:       string(MeasureWaterLevel),
			Time:       t,
			Suppressed: false,
			Message:    fmt.Sprintf("Water level %v below limit %v", v, limit),
		}
	}
	return []*database.Measurement{&m}, a, nil
}

// WaterLevel in inches
func WaterLevel(calibration [2]float64) (float64, error) {
	if !env.IsProd() {
		return -1.5, nil // mock data
	}
	raw, err := readAdc(channel0, 4)
	if err != nil {
		return 0, err
	}

	return measurementToInches(raw, calibration), nil
}

// calibration is the measured voltage at max water level and at -4 inches
func measurementToInches(value int16, calibration [2]float64) float64 {
	cv0 := calibration[0] / resolution
	cv1 := calibration[1] / resolution
	m := (cv1 - cv0) / (float64(-4) - float64(0))
	b := float64(calibration[0])
	return m*float64(value) + b
}
