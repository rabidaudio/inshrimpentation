package instruments

import (
	"github.com/rabidaudio/api/env"
)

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
