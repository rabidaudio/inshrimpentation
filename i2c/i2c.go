// Package i2c wraps go-rpio for a nicer, more Go-like interface
package i2c

import (
	"fmt"

	"github.com/peergum/go-rpio/v5"
)

type Address uint8

type Bus rpio.I2cNum

const (
	// Bus0 = Bus(rpio.I2c0)
	Bus1 = Bus(rpio.I2c1)
	// Bus2 = Bus(rpio.I2c2)
)

// annoyingly this i2c code doesn't expose real errors, so we re-map them
type I2CError int

var _ error = *new(I2CError)

const (
	i2cReasonOK                 = 0               /*!< Success */
	i2cErrorNACK                = 1 << (iota - 1) /*!< Received a NACK */
	i2cErrorClockStretchTimeout                   /*!< Received Clock Stretch Timeout */
	i2cErrorData                                  /*!< Not all data is sent / received */
	i2cErrorTimeout                               /*!< Time out occurred during sending */
)

const (
	ErrNack         I2CError = i2cErrorNACK
	ErrClockTimeout I2CError = i2cErrorClockStretchTimeout
	ErrData         I2CError = i2cErrorData
	ErrTimeout      I2CError = i2cErrorTimeout
)

func (e I2CError) Error() string {
	switch e {
	case i2cErrorNACK:
		return "Received a NACK"
	case i2cErrorClockStretchTimeout:
		return "Received Clock Stretch Timeout"
	case i2cErrorData:
		return "Not all data is sent / received"
	case i2cErrorTimeout:
		return "Time out occurred during sending"
	default:
		return fmt.Sprintf("unknown error: %v", int(e))
	}
}

type I2CDevice struct {
	wrapped *rpio.I2cDevice
}

// Open connects to the given bus. Note that rpio.Open is not done and needs to
// be managed separately, since it's a singleton instance and multiple services
// may access it
func Open(bus Bus, addr Address) (*I2CDevice, error) {
	dev, err := rpio.I2cBegin(rpio.I2cNum(bus), uint32(addr))
	if err != nil {
		return nil, err
	}
	return &I2CDevice{wrapped: dev}, nil
}

func (i *I2CDevice) Read(size uint, out []byte) error {
	res := i.wrapped.I2cRead(out, uint32(size))
	if res == 0 {
		return nil
	}
	return fmt.Errorf("i2c: read: error %w", I2CError(res))
}

func (i *I2CDevice) Write(data []byte) error {
	res := i.wrapped.I2cWrite(data...)
	if res == 0 {
		return nil
	}
	return fmt.Errorf("i2c: write: error %w", I2CError(res))
}

func (i *I2CDevice) Close() error {
	i.wrapped.I2cEnd()
	return nil
}
