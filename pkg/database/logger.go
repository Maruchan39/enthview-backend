package database

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

const defaultSlowQueryThreshold = time.Second

type GormLogger struct {
	SlowThreshold         time.Duration
	SkipErrRecordNotFound bool
	Level                 gormlogger.LogLevel
}

func NewGormLogger() *GormLogger {
	return &GormLogger{
		SkipErrRecordNotFound: true,
		SlowThreshold:         defaultSlowQueryThreshold,
	}
}

func (l *GormLogger) LogMode(level gormlogger.LogLevel) gormlogger.Interface {
	l.Level = level

	return l
}

func (l *GormLogger) Info(ctx context.Context, s string, args ...interface{}) {
	if l.Level < gormlogger.Info {
		return
	}

	slog.InfoContext(ctx, s, args...)
}

func (l *GormLogger) Warn(ctx context.Context, s string, args ...interface{}) {
	if l.Level < gormlogger.Warn {
		return
	}

	slog.WarnContext(ctx, s, args...)
}

func (l *GormLogger) Error(ctx context.Context, s string, args ...interface{}) {
	if l.Level < gormlogger.Error {
		return
	}

	slog.ErrorContext(ctx, s, args...)
}

func (l *GormLogger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	elapsed := time.Since(begin)
	sql, _ := fc()

	attrs := []any{
		"duration", elapsed.String(),
		"sql", sql,
	}

	if err != nil && !(errors.Is(err, gorm.ErrRecordNotFound) && l.SkipErrRecordNotFound) {
		slog.ErrorContext(ctx, "Failed to perform query", append(attrs, "error", err)...)
		return
	}

	if l.SlowThreshold != 0 && elapsed > l.SlowThreshold {
		slog.WarnContext(ctx, "Slow query detected", attrs...)
		return
	}

	if l.Level < gormlogger.Info {
		return
	}

	slog.InfoContext(ctx, "Query succeeded", attrs...)
}
