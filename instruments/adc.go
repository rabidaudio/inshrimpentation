package instruments

import (
	"math"
	"time"

	"github.com/rabidaudio/inshrimpentation/ads1015"
	"github.com/rabidaudio/inshrimpentation/i2c"
)

// the full-scale resolution is set to +/- 4.096, at 12 bits
var resolution float64 = 2 * 4.096 / math.Pow(2, 12)

type channel ads1015.Config

var (
	channel0 = channel(ads1015.ChannelSingle0)
	channel1 = channel(ads1015.ChannelSingle1)
	channel2 = channel(ads1015.ChannelSingle2)
	channel3 = channel(ads1015.ChannelSingle3)
)

func readAdc(channel channel, avgsamples int) (int16, error) {
	i, err := i2c.Open(i2c.Bus1, i2c.Address(ads1015.DefaultAddress))
	if err != nil {
		return 0, err
	}

	adc := ads1015.ADC{Bus: i}
	defer adc.Close()

	// TODO: alert pin?

	adc.Configure(
		ads1015.Config(channel), // select channel
		ads1015.DataRate128SPS,  // slowest data rate for highest quality
		ads1015.ResolutionHalf,  // to measure 0-3V, we need to use the +/-4V resolution setting
	)

	samples := make([]int16, avgsamples)
	for i := range avgsamples {
		// the rpio i2c code tends to flake out sometimes, so use a backoff
		reading, err := RetryWithBackoff(adc.ReadOnce, 0.5, 3)
		if err != nil {
			return 0, err
		}
		samples[i] = reading
	}
	var sum int64 = 0
	for i := range avgsamples {
		sum += int64(i)
	}

	return int16(sum / int64(avgsamples)), nil
}

func RetryWithBackoff[T any](op func() (T, error), backoff float64, maxattempts int) (T, error) {
	attempts := 0
	for {
		v, err := op()
		if err == nil {
			return v, nil
		}
		attempts += 1
		if attempts >= maxattempts {
			var zero T
			return zero, err
		}
		time.Sleep(time.Duration(backoff * math.Pow(2, float64(attempts))))
	}
}
