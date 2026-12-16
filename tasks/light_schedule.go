package tasks

import (
	"context"
	"fmt"
	"reflect"
	"time"

	"github.com/rabidaudio/inshrimpentation/database"
	"github.com/rabidaudio/inshrimpentation/dni"
	"github.com/rabidaudio/inshrimpentation/instruments"
	"github.com/rabidaudio/inshrimpentation/logger"
)

const peakBrightnessWatts = float64(5 * 1) // 5V @ 1A
const tankAreaM2 = float64(.17 * .21)      // 17cm*21cm
const peakIrradiance = peakBrightnessWatts / tankAreaM2

// the levels for each channel in % (i.e. 0 to 1 or 100%)
type LightLevels struct {
	White float64 `yaml:"white" json:"white"`
	Blue  float64 `yaml:"blue" json:"blue"`
}

type LightingConfig struct {
	// scale the computed irradiance by this before applying
	ScaleFactor float64 `yaml:"scale_factor" json:"scale_factor"`
	// When irradiance is zero, use these levels intead
	MinLevels LightLevels `yaml:"min_levels" json:"min_levels"`
}

// global instance
var lightIr dni.Irradiance

func init() {
	database.RegisterOptionType(string(AmbientLighting), reflect.TypeOf(LightingConfig{}))
}

func setAmbientLighting(ctx context.Context, opts any) ([]*database.Measurement, *database.Alert, error) {
	pops, ok := opts.(LightingConfig)
	if !ok {
		return nil, nil, fmt.Errorf("invalid opts: %v", opts)
	}
	if lightIr == nil {
		// lazy init
		ir, err := dni.New()
		if err != nil {
			return nil, nil, err
		}
		lightIr = ir
	}

	now := time.Now()
	ir := lightIr.At(now) // the irradiance in W/m^2
	if pops.ScaleFactor > 0 {
		ir *= pops.ScaleFactor
	}
	ll := instruments.LightLevels{
		Blue:  irradianceToLevel(ir),
		White: irradianceToLevel(ir),
	}
	min := instruments.LightLevels{
		Blue:  instruments.FloatToLevel(pops.MinLevels.Blue),
		White: instruments.FloatToLevel(pops.MinLevels.White),
	}
	if ll.Blue < min.Blue {
		ll.Blue = min.Blue
	}
	if ll.White < min.White {
		ll.White = min.White
	}

	logger.Infoc(ctx, "setting lighting to white=%v blue=%v", ll.White, ll.Blue)
	err := instruments.Lights().SetLevels(ll, false)
	return nil, nil, err
}

func irradianceToLevel(ir float64) instruments.LightLevel {
	return instruments.FloatToLevel(ir / peakIrradiance)
}
