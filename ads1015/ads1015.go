package ads1015

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"time"
)

// https://www.ti.com/lit/ds/symlink/ads1015.pdf

const DefaultAddress uint8 = 0x48

// registers (16bit)
const (
	rConversion = 0 // 12 bits, MSB-sided
	rConfig     = 1
	rThreshLow  = 2 // 12 bits, MSB-sided
	rThreshHigh = 3 // 12 bits, MSB-sided
)

// Configuration register fields
var (
	// reading: 0 if device is performing conversion
	// writing: (in one-shot mode) start conversion
	os uint16 = (1 << 15)

	// MUX [14..12]
	// select measurement channels
	// single is ground referenced, differential is between
	// two channels
	ChannelDifferential01 = Config{0b000, 3, 12}
	ChannelDifferential03 = Config{0b001, 3, 12}
	ChannelDifferential13 = Config{0b010, 3, 12}
	ChannelDifferential23 = Config{0b011, 3, 12}
	ChannelSingle0        = Config{0b100, 3, 12}
	ChannelSingle1        = Config{0b101, 3, 12}
	ChannelSingle2        = Config{0b110, 3, 12}
	ChannelSingle3        = Config{0b111, 3, 12}

	// PGA [11..9]
	// Programmable gain amplifier, sets the full-scale range,
	// thus effecting the lsb size
	ResolutionOneThird = Config{0b000, 3, 9}
	ResolutionHalf     = Config{0b001, 3, 9}
	ResolutionStandard = Config{0b010, 3, 9}
	Resolution2x       = Config{0b100, 3, 9}
	Resolution4x       = Config{0b101, 3, 9}
	// b110 and b111 also are 4x

	// MODE [8]
	ModeContinuous = Config{0, 1, 8}
	ModeOneShot    = Config{1, 1, 8}

	// DR [7..5]
	// Data rate in samples per second.
	// thus converson time is 1/DR
	DataRate128SPS  = Config{0b000, 3, 5}
	DataRate250SPS  = Config{0b001, 3, 5}
	DataRate490SPS  = Config{0b010, 3, 5}
	DataRate920SPS  = Config{0b011, 3, 5}
	DataRate1600SPS = Config{0b100, 3, 5}
	DataRate2400SPS = Config{0b101, 3, 5}
	DataRate3300SPS = Config{0b110, 3, 5}
	// b111 is also DataRate3300SPS

	// COMP_MODE [4]
	ComparatorTraditional = Config{0, 1, 4}
	ComparatorWindow      = Config{1, 1, 4}

	// COMP_POL [3]
	ComparatorPolarityActiveLow  = Config{0, 1, 3}
	ComparatorPolarityActiveHigh = Config{1, 1, 3}

	// COMP_LAT [2]
	// This bit controls whether the ALERT/RDY pin latches after being asserted or
	// clears after conversions are within the margin of the upper and lower threshold
	// values.
	// This bit serves no function on the ADS1013.
	// 0b : Nonlatching comparator . The ALERT/RDY pin does not latch when asserted
	// (default).
	// 1b : Latching comparator. The asserted ALERT/RDY pin remains latched until
	// conversion data are read by the controller or an appropriate SMBus alert
	// response is sent by the controller. The device responds with an address, and
	// is the lowest address currently asserting the ALERT/RDY bus line.
	ComparatorNonLatching = Config{0, 1, 2}
	ComparatorLatching    = Config{1, 1, 2}

	// COMP_QUE [1..0]
	// These bits perform two functions. When set to 11, the comparator is disabled
	// and the ALERT/RDY pin is set to a high-impedance state. When set to any other
	// value, the ALERT/RDY pin and the comparator function are enabled, and the set
	// value determines the number of successive conversions exceeding the upper or
	// lower threshold required before asserting the ALERT/RDY pin.
	// These bits serve no function on the ADS1013.
	// 00b : Assert after one conversion
	// 01b : Assert after two conversions
	// 10b : Assert after four conversions
	// 11b : Disable comparator and set ALERT/RDY pin to high-impedance (default)
	ComparatorOnce      = Config{0b00, 2, 0}
	ComparatorTwice     = Config{0b01, 2, 0}
	ComparatorFourTimes = Config{0b10, 2, 0}
	ComparatorDisabled  = Config{0b11, 2, 0}
)

var defaultConfig, _ = mergeConfigs(
	ChannelDifferential01,
	DataRate1600SPS,
	ModeOneShot,
	ResolutionStandard,
	ComparatorTraditional,
	ComparatorPolarityActiveLow,
	ComparatorNonLatching,
	ComparatorDisabled,
)

type I2C interface {
	io.Closer
	Read(size uint, out []byte) error
	Write(data []byte) error
}

type ADC struct {
	Bus I2C

	pinEdge      chan struct{}
	config       uint16
	configLoaded bool
}

func (adc *ADC) Configure(conf ...Config) {
	if !adc.configLoaded {
		adc.config = defaultConfig
		adc.configLoaded = true
	}
	val, mask := mergeConfigs(conf...)
	adc.config = (adc.config & ^mask) | val
}

// to use alert/ready,
// set highthresh = (1 << 7), lowthresh = 0
func (adc *ADC) ReadOnce() (int16, error) {
	adc.Configure(ModeOneShot) // ensure we're in 1-shot mode

	// write rConfig with OS set
	if err := adc.writeRegister(rConfig, adc.config|os); err != nil {
		return 0, err
	}
	// TODO: wait, poll, or check RDY flag
	if adc.pinEdge == nil {
		time.Sleep(30*time.Microsecond + adc.conversionTime()) // wait for startup and conversion
	} else {
		<-adc.pinEdge // wait for ready flag
	}

	// read conversion value
	val, err := adc.readRegister(rConversion)
	return int16(val >> 4), err // 12 bit signed
}

func (adc *ADC) ReadContinuous(ctx context.Context, out chan int16) error {
	adc.Configure(ModeContinuous)
	defer close(out)

	if err := adc.writeRegister(rConfig, adc.config); err != nil {
		return err
	}

	var tickerChan <-chan time.Time
	if adc.pinEdge == nil {
		ticker := time.NewTicker(adc.conversionTime())
		defer ticker.Stop()
		tickerChan = ticker.C
	}
	for {
		select {
		case <-adc.pinEdge:
		case <-tickerChan:
			val, err := adc.readRegister(rConversion)
			if err != nil {
				return err
			}
			out <- int16(val >> 4) // 12 bit signed
		case <-ctx.Done():
			return nil
		}
	}
}

// If using the Alert/Ready pin, set this
// channel and emit on edge
// (e.g. falling edge if default active low state)
func (adc *ADC) UseAlertReadyPin(pinEdge chan struct{}, alertMode bool) error {
	// NOTE: if using one-shot mode, only works if active low -- is that true??
	// if adc.configMatches(ModeOneShot) && adc.configMatches(ComparatorPolarityActiveHigh) {
	// 	return fmt.Errorf("ads1015: ")
	// }

	// 7.3.8 Conversion Ready Pin
	if alertMode {
		// write (1<<15) to rThreshHigh, (0<<15) to rThreshLow
		if err := adc.writeRegister(rThreshHigh, 1<<15); err != nil {
			return err
		}
		if err := adc.writeRegister(rThreshLow, 0<<15); err != nil {
			return err
		}
	}
	// make sure COMP_QUE is enabled
	if adc.configMatches(ComparatorDisabled) {
		adc.Configure(ComparatorOnce)
	}

	adc.pinEdge = pinEdge
	return nil
}

func (adc *ADC) UseComparator(low, high uint16) error {
	adc.Configure(ComparatorLatching)
	if err := adc.writeRegister(rThreshLow, low<<4); err != nil {
		return err
	}
	if err := adc.writeRegister(rThreshHigh, high<<4); err != nil {
		return err
	}
	return nil
}

func (adc *ADC) configMatches(c Config) bool {
	adc.Configure() // insure initialized
	return (adc.config & c.mask()) == c.val()
}

func (adc *ADC) conversionTime() time.Duration {
	// TODO: should there be a buffer in here?
	if adc.configMatches(DataRate128SPS) {
		return time.Duration(math.Ceil(float64(time.Second) / 128.0))
	} else if adc.configMatches(DataRate250SPS) {
		return time.Duration(math.Ceil(float64(time.Second) / 250.0))
	} else if adc.configMatches(DataRate490SPS) {
		return time.Duration(math.Ceil(float64(time.Second) / 490.0))
	} else if adc.configMatches(DataRate920SPS) {
		return time.Duration(math.Ceil(float64(time.Second) / 920.0))
	} else if adc.configMatches(DataRate1600SPS) {
		return time.Duration(math.Ceil(float64(time.Second) / 1600.0))
	} else if adc.configMatches(DataRate2400SPS) {
		return time.Duration(math.Ceil(float64(time.Second) / 2400.0))
	} else {
		return time.Duration(math.Ceil(float64(time.Second) / 3300.0))
	}
}

func (adc *ADC) Close() error {
	return adc.Bus.Close()
}

func (adc *ADC) writeRegister(reg uint8, val uint16) error {
	buf := []byte{
		reg,
		byte(val >> 8),
		byte(val & 0xff),
	}
	err := adc.Bus.Write(buf)
	if err != nil {
		return fmt.Errorf("ads1015: writeRegister: %w", err)
	}
	return nil
}

func (adc *ADC) readRegister(reg uint8) (uint16, error) {
	buf := []byte{
		reg,
	}
	if err := adc.Bus.Write(buf); err != nil {
		return 0, fmt.Errorf("ads1015: readRegister: write: %w", err)
	}
	out := make([]byte, 2)
	if err := adc.Bus.Read(2, out); err != nil {
		return 0, fmt.Errorf("ads1015: readRegister: read: %w", err)
	}
	return binary.BigEndian.Uint16(out), nil
}
