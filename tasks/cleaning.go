package tasks

import (
	"context"
	"time"

	"github.com/rabidaudio/inshrimpentation/database"
)

func needsCleaning(ctx context.Context, opts any) ([]*database.Measurement, *database.Alert, error) {
	return nil, &database.Alert{
		Type:       string(NeedsCleaning),
		Time:       time.Now(),
		Suppressed: false,
		Message:    "It's time to clean the tank",
	}, nil
}
