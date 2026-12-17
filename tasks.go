package main

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/rabidaudio/inshrimpentation/database"
	"github.com/rabidaudio/inshrimpentation/logger"
	"golang.org/x/sync/errgroup"
)

type Task string

const (
	MeasureWaterLevel  Task = Task(database.WaterLevel)
	MeasureTemperature Task = Task(database.Temperature)
	// TakePhoto
	// MeasureBrightness
	// MeasureAlgae
	//

	NeedsCleaning   Task = "needs_cleaning"
	AmbientLighting Task = "ambient_lighting"
)

type taskRunner func(ctx context.Context, opts any) ([]*database.Measurement, *database.Alert, error)

var taskRunners = map[Task]taskRunner{
	MeasureWaterLevel:  measureWaterLevel,
	MeasureTemperature: measureTemperature,
	NeedsCleaning:      needsCleaning,
	AmbientLighting:    setAmbientLighting,
}

func AllTasks() []Task {
	return slices.Collect(maps.Keys(taskRunners))
}

func MeasurementTasks() []Task {
	return []Task{
		MeasureWaterLevel,
		MeasureTemperature,
		// MeasureBrightness, MeasureAlgae
	}
}

func Monitor(ctx context.Context) ([]*database.Measurement, []*database.Alert, error) {
	return RunTasks(ctx, false, true, AllTasks()...)
}

func Measure(ctx context.Context) ([]*database.Measurement, error) {
	mm, _, err := RunTasks(ctx, true, false, MeasurementTasks()...)
	return mm, err
}

func RunTasks(ctx context.Context, force bool, save bool, tasks ...Task) ([]*database.Measurement, []*database.Alert, error) {
	logger.Debugc(ctx, "running tasks force=%v save=%v %v\n", force, save, tasks)
	db := database.GetDB(ctx)

	configs, err := db.GetConfigs(ctx)
	if err != nil {
		return nil, nil, err
	}
	tc := map[Task]*database.Config{}
	for _, c := range configs {
		tc[Task(c.Type)] = c
	}

	// by using buffered channels we reduce the amount of routine switching
	mmc := make(chan *database.Measurement, len(tasks))
	aac := make(chan *database.Alert, len(tasks))

	tasksRun := map[Task]time.Time{}
	var mapLock sync.Mutex

	cwg, ectx := errgroup.WithContext(ctx)

	// runners
	rwg := sync.WaitGroup{}
	for _, t := range tasks {
		rwg.Go(func() {
			c := tc[t]
			if c == nil {
				logger.Debugc(ctx, "tasks: skipping %v, reason: not configured\n", t)
				return
			}
			if force {
				logger.Debugc(ctx, "tasks: running %v, reason: forced\n", t)
			} else if !c.Enabled {
				logger.Debugc(ctx, "tasks: skipping %v, reason: disabled\n", t)
				return
			} else if !c.IsDue() {
				logger.Debugc(ctx, "tasks: skipping %v, reason: due in: %v\n", t, c.DueIn())
				return
			} else {
				logger.Infoc(ctx, "tasks: running %v, reason: due at: %v\n", t, c.DueAt())
			}

			runner := taskRunners[t]
			m, a, err := runner(ectx, c.Options)
			for _, mm := range m {
				mmc <- mm
			}
			if a != nil {
				aac <- a
			}
			// instead of crashing, add an alert for any errors
			if err != nil {
				aac <- &database.Alert{
					Type:    fmt.Sprintf("error:%s", t),
					Time:    time.Now(),
					Message: fmt.Errorf("task failed [%v]: %w", t, err).Error(),
				}
			}
			mapLock.Lock()
			defer mapLock.Unlock()

			tasksRun[t] = time.Now()
		})
	}

	var mm []*database.Measurement
	var aa []*database.Alert

	cwg.Go(func() error {
		for m := range mmc {
			mm = append(mm, m)
			if save {
				err := db.Record(ectx, m)
				if err != nil {
					return err
				}
			}
		}
		return nil
	})
	cwg.Go(func() error {
		for a := range aac {
			aa = append(aa, a)
			if save {
				err := db.AddAlert(ectx, a)
				if err != nil {
					return err
				}
			}
		}
		return nil
	})

	// when the runners finish, close the channels and record runs
	cwg.Go(func() error {
		rwg.Wait()
		close(mmc)
		close(aac)

		if save {
			for t, at := range tasksRun {
				if err = db.TrackRun(ectx, string(t), at); err != nil {
					return err
				}
			}
		}
		return nil
	})

	// wait for collectors and runners to complete
	err = cwg.Wait()
	return mm, aa, err
}
