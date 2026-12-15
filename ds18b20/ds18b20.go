// Package ds18b20 reads from connected 1-wire temperature sensor.
// Note: must have `dtoverlay=w1-gpio` enabled, with kernel modules
// for w1-gpio w1-therm enabled
// https://docs.onion.io/omega2-docs/communicating-with-1w-devices.html
package ds18b20

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const devPath = "/sys/bus/w1/devices/28-*"

type Sensor string

var ErrCrcFailed = fmt.Errorf("ds18b20: crc check failed")
var ErrParseError = fmt.Errorf("ds18b20: invalid return format")

// return a list of all connected devices
func List() ([]Sensor, error) {
	matches, err := filepath.Glob(devPath)
	if err != nil {
		return nil, err
	}
	res := make([]Sensor, len(matches))
	for i, m := range matches {
		res[i] = Sensor(filepath.Base(m))
	}
	return res, nil
}

// Read returns the reported temperature in celcius
func (s Sensor) Read() (float64, error) {
	data, err := os.ReadFile(filepath.Join(string(s), "w1_slave"))
	if err != nil {
		return 0, err
	}
	return parse(string(data))
}

func parse(data string) (float64, error) {
	var val float64
	detected := 0

	for l := range strings.Lines(data + "\n") {
		l = strings.TrimSpace(l)
		if strings.Contains(l, "crc=") {
			_, res, ok := strings.CutLast(l, " ")
			if !ok {
				return 0, ErrParseError
			}
			if res == "NO" {
				return 0, ErrCrcFailed
			} else if res == "YES" {
				detected += 1
			} else {
				return 0, ErrParseError
			}
		} else if strings.Contains(l, "t=") {
			_, res, _ := strings.CutLast(l, "t=")
			v, err := strconv.ParseFloat(res, 64)
			if err != nil {
				return 0, err
			}
			val = v
			detected += 1
		}
	}
	if detected < 2 {
		return 0, ErrParseError
	}
	return val / 1000.0, nil
}
