package logger

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/rabidaudio/api/env"
	sqldblogger "github.com/simukti/sqldb-logger"
)

func Configure(verbose bool) {
	level := slog.LevelWarn
	if env.IsProd() || verbose {
		level = slog.LevelInfo
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: level})))
}

func Logger() *slog.Logger {
	return slog.Default()
}

func WithLogger(ctx context.Context, l *slog.Logger) context.Context {
	return context.WithValue(ctx, "logger", l)
}

func GetLogger(ctx context.Context) *slog.Logger {
	return ctx.Value("logger").(*slog.Logger)
}

func Log(ctx context.Context, level slog.Level, msg string, args ...any) {
	slog.Default().Log(ctx, level, fmt.Sprintf(msg, args...))
}

func Warn(msg string, args ...any) {
	Log(nil, slog.LevelWarn, msg, args...)
}

func Warnc(ctx context.Context, msg string, args ...any) {
	Log(ctx, slog.LevelWarn, msg, args...)
}

func Info(msg string, args ...any) {
	Log(nil, slog.LevelInfo, msg, args...)
}

func Infoc(ctx context.Context, msg string, args ...any) {
	Log(ctx, slog.LevelInfo, msg, args...)
}

func Debug(msg string, args ...any) {
	Log(nil, slog.LevelDebug, msg, args...)
}

func Debugc(ctx context.Context, msg string, args ...any) {
	Log(ctx, slog.LevelDebug, msg, args...)
}

func Fatal(msg string, args ...any) {
	Fatalc(nil, msg, args...)
}

func Fatalc(ctx context.Context, msg string, args ...any) {
	Log(ctx, slog.LevelError, msg, args...)
	os.Exit(1)
}

type SqlLoggerAdapter struct {
	*slog.Logger
}

func (a SqlLoggerAdapter) Log(ctx context.Context, level sqldblogger.Level, msg string, data map[string]interface{}) {
	var attrs []any
	for k, v := range data {
		attrs = append(attrs, slog.Attr{Key: k, Value: slog.AnyValue(v)})
	}
	a.Logger.Log(ctx, changeLevel(level), msg, attrs...)
}

func changeLevel(l sqldblogger.Level) slog.Level {
	switch l {
	case sqldblogger.LevelTrace:
		return slog.LevelDebug - 1
	case sqldblogger.LevelDebug:
		return slog.LevelDebug
	case sqldblogger.LevelInfo:
		return slog.LevelInfo
	case sqldblogger.LevelError:
		return slog.LevelError
	default:
		return slog.Level((l - 2) * 4)
	}
}
