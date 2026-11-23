package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/rabidaudio/api/env"
	"github.com/rabidaudio/inshrimpentation/database"
	"github.com/rabidaudio/inshrimpentation/instruments"
	"github.com/rabidaudio/inshrimpentation/logger"
	"github.com/rabidaudio/inshrimpentation/server"
	"github.com/rabidaudio/inshrimpentation/tasks"
)

func main() {
	var cmd string
	if len(os.Args) >= 2 {
		cmd = os.Args[1]
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	ctx = logger.WithLogger(ctx, logger.Logger())

	db, err := database.Init()
	if err != nil {
		logger.Fatalc(ctx, "unable to start database: %v\n", err)
	}
	defer db.Close()
	ctx = database.WithDB(ctx, db)

	switch cmd {
	case "measure":
		measure(ctx)
	case "configure":
		if len(os.Args) < 3 {
			logger.Fatalc(ctx, "path required")
		}
		path := os.Args[2]
		err = configure(ctx, path)
		if err != nil {
			logger.Fatalc(ctx, "configure: %v\n", err)
		}
	case "check":
		err := check(ctx)
		if err != nil {
			logger.Fatalc(ctx, "configure: %v\n", err)
		}

	default:
		cctx, cancel := context.WithCancelCause(ctx)

		go func() {
			err := monitor(cctx)
			if err != nil {
				logger.Log(ctx, slog.LevelWarn, "monitor: problem running tasks: %v\n", err)
			}
			cancel(err) // interrupt the server
		}()
		serve(cctx)
	}
}

func serve(ctx context.Context) {
	logger.Infoc(ctx, "server: starting, env: %v\n", env.Env())

	var assets server.AssetHost
	var err error
	if env.IsDev() {
		// in dev we want to use the local assets so that we can pickup changes
		assets, err = server.DevServerAssets(ctx, "http://localhost:8888")
	} else {
		// in production we want the assets statically bundled into the binary
		assets, err = server.StaticEmbeddedAssets(frontendFS, "frontend/dist")
	}
	if err != nil {
		logger.Fatalc(ctx, "server: unable to open assets: %v\n", err)
	}

	db := database.GetDB(ctx)
	app := server.NewServer(db, assets)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := ":" + port
	if env.IsDev() {
		// explicitly bind to localhost in dev to avoid security warnings
		addr = "localhost" + addr
	}
	s := http.Server{Addr: addr, Handler: app}

	esrv := make(chan error)
	go func() {
		fmt.Printf("server: starting on %v\n", addr)
		err := s.ListenAndServe()
		if err != nil {
			if errors.Is(err, http.ErrServerClosed) {
				fmt.Printf("server: shutdown\n")
			} else {
				esrv <- err
			}
		}
		close(esrv)
	}()

	select {
	case err := <-esrv:
		if err != nil {
			logger.Fatalc(ctx, "server: error %v", err)
		}
	case <-ctx.Done():
		// Give in-flight requests a bounded window to finish.
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := s.Shutdown(sctx); err != nil {
			fmt.Println("server: graceful shutdown failed, forcing close:", err)
			_ = s.Close()
			os.Exit(1)
		}
	}
}

// periodically check the status of the tank
func monitor(ctx context.Context) error {
	logger.Infoc(ctx, "monitor: starting\n")
	for {
		check(ctx)

		time.Sleep(5 * time.Minute) // TODO: what's the lowest interval?
		// TODO: should we read the database and schedule? what if the configurations change?
	}
}

func check(ctx context.Context) error {
	logger.Infoc(ctx, "monitor: running tasks\n")
	_, alerts, err := tasks.RunAllTasks(ctx, false)
	if err != nil {
		return err
	}
	for _, a := range alerts {
		logger.Infoc(ctx, "alert: %v: %v\n", a.Type, a.Message)
	}
	return nil
}

func measure(ctx context.Context) {
	mm, err := instruments.Measure(ctx)
	if err != nil {
		logger.Fatalc(ctx, "measure: %v\n", err)
	}
	for _, m := range mm {
		logger.Infoc(ctx, "[%v] %v: %v\n", m.Time, m.Type, m.Formatted())
	}
}
