// Package gni computs the average direct normal irradiance (effectively a measure
// of brightness of the sun) from NSRDB data.
// The included dataset was downloaded from https://nsrdb.nlr.gov/data-viewer and
// reports the irradiance for a TDY (typical direct (normal irradiance) year).
// See also: https://docs.nlr.gov/docs/fy14osti/60886.pdf
package gni

import (
	"bufio"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"time"
)

const skipLines = 3

const measureOffsetFromHour = 30 * time.Minute // the measurements are at e.g. 12:30 not 12:00

type Irradiance struct {
	data []float64 // table of hourOfYear 24*(dayOfYear-1) to DNI in w/m2
	tz   *time.Location
}

func Default() (*Irradiance, error) {
	f, err := dataFS.Open("data/970250_33.77_-84.38_tdy-2025.csv")
	if err != nil {
		return nil, err
	}
	defer f.Close()

	return Read(f, time.UTC)
}

func Read(r io.Reader, tz *time.Location) (*Irradiance, error) {
	b := bufio.NewReader(r)
	for range skipLines {
		_, _, err := b.ReadLine()
		if err != nil {
			return nil, err
		}
	}

	c := csv.NewReader(b)
	c.ReuseRecord = true

	ir := Irradiance{
		data: make([]float64, 366*24),
		tz:   tz,
	}
	for {
		r, err := c.Read()
		if errors.Is(err, io.EOF) {
			return &ir, nil
		}
		if err != nil {
			return nil, err
		}
		t, v, err := parseRow(r, tz)
		if err != nil {
			return nil, err
		}
		ir.data[ir.indexOf(t)] = v
	}
}

// Function At returns the expected irradiance in W/m^2 at the given time,
// by looking the Clearsky GNI on a typical year and linearly interpreting
// within the hour.
// NOTE: all times are considered times, as the dataset is normalized to the
// local time
func (i *Irradiance) At(t time.Time) float64 {
	t = t.In(i.tz)
	il := i.indexOf(t)
	ih := il + 1
	if ih >= len(i.data) {
		ih = 0 // wrap around for the last hour of year
	}
	// mx+b where m=f(ih)-f(il)/1h and b = f(il)
	// and x is the duration since il
	fil, fih := i.data[il], i.data[ih]
	m := (fih - fil) / float64(1*time.Hour)
	x := float64(timeOfDay(t) - idxToTimeOfDay(il))
	b := fil
	return m*x + b
}

func parseRow(r []string, tz *time.Location) (time.Time, float64, error) {
	// Year,Month,Day,Hour,Minute,Temperature,Alpha,Aerosol Optical Depth,Asymmetry,Clearsky DHI,Clearsky DNI,Clearsky GHI,Cloud Fill Flag,Cloud Type,Dew Point,DHI,DNI,Fill Flag,GHI,Ozone,Relative Humidity,Solar Zenith Angle,SSA,Surface Albedo,Pressure,Precipitable Water,Wind Direction,Wind Speed
	if len(r) < 12 {
		return time.Time{}, 0, fmt.Errorf("dni: not enough columns: %v", r)
	}
	ri := make([]int, 5)
	for i := range 5 {
		v, err := strconv.ParseInt(r[i], 10, 32)
		if err != nil {
			return time.Time{}, 0, fmt.Errorf("dni: parseint: %v", r[i])
		}
		ri[i] = int(v)
	}
	// NOTE: sheet times are UTC
	t := time.Date(ri[0], time.Month(ri[1]), ri[2], ri[3], ri[4], 0, 0, tz)
	gni := r[11]
	v, err := strconv.ParseFloat(gni, 64)
	if err != nil {
		return time.Time{}, 0, fmt.Errorf("dni: parsefloat: %v", gni)
	}
	return t, v, nil
}

func dayOfYear(t time.Time) int {
	yd := t.YearDay()
	feb29 := time.Date(t.Year(), time.February, 29, 0, 0, 0, 0, t.Location())
	// data set contains 366 days. If not leap year, we need to skip it
	if feb29.Month() != time.February && yd >= feb29.YearDay() {
		return yd + 1
	}
	return yd
}

func (i *Irradiance) indexOf(t time.Time) int {
	t = t.In(i.tz)
	d := dayOfYear(t) - 1
	hour := t.Hour()
	// create a time at the top of the hour
	a := time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), 0, 0, 0, t.Location())
	// account for offset
	a = a.Add(measureOffsetFromHour)
	if t.Before(a) {
		hour -= 1
	}
	v := 24*d + hour
	if v < 0 {
		v += 366 * 24
	}
	return v
}

func idxToTimeOfDay(idx int) time.Duration {
	hour := idx % 24
	return time.Duration(hour)*time.Hour + measureOffsetFromHour
}

func atMidnight(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func timeOfDay(t time.Time) time.Duration {
	return t.Sub(atMidnight(t))
}
