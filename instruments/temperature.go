package instruments

import (
	"fmt"

	"github.com/rabidaudio/api/env"
	"github.com/rabidaudio/inshrimpentation/ds18b20"
	"github.com/rabidaudio/inshrimpentation/logger"
)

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
