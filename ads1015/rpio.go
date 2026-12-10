package ads1015

import (
	"fmt"

	"github.com/peergum/go-rpio/v5"
)

type rpioI2cBus struct {
	*rpio.I2cDevice
}

func (i *rpioI2cBus) Read(size uint, out []byte) error {
	res := i.I2cDevice.I2cRead(out, uint32(size))
	if res == 0 {
		return nil
	}
	return fmt.Errorf("i2c: read: error %w", rpioI2cError(res))
}

func (i *rpioI2cBus) Write(data []byte) error {
	res := i.I2cDevice.I2cWrite(data...)
	if res == 0 {
		return nil
	}
	return fmt.Errorf("i2c: write: error %w", rpioI2cError(res))
}

func (i *rpioI2cBus) Close() error {
	i.I2cDevice.I2cEnd()
	return rpio.Close()
}

func Open() (*ADC, error) {
	return OpenAddress(DefaultAddress)
}

func OpenAddress(addr uint8) (*ADC, error) {
	if err := rpio.Open(); err != nil {
		return nil, fmt.Errorf("rpio open: %w", err)
	}

	dev, err := rpio.I2cBegin(rpio.I2c1, uint32(addr))
	if err != nil {
		return nil, fmt.Errorf("i2c begin: %w", err)
	}
	bus := rpioI2cBus{I2cDevice: dev}
	return &ADC{Bus: &bus}, nil
}

// annoyingly this i2c code doesn't expose real errors, so we re-map them
type rpioI2cError int

func (e rpioI2cError) Error() string {
	switch e {
	case 1:
		return "Received a NACK"
	case 2:
		return "Received Clock Stretch Timeout"
	case 4:
		return "Not all data is sent / received"
	case 8:
		return "Time out occurred during sending"
	default:
		return fmt.Sprintf("ubknown error: %v", int(e))
	}
}
