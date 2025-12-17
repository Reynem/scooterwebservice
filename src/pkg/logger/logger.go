package logger

import (
	"context"

	"go.uber.org/zap"
)

const (
	devLogLevel        = "dev"
	infoLogLevel       = "info"
	loggerRequestIDKey = "x-request-id"
	loggerTraceIDKey   = "x-trace-id"
	LoggerKey          = "logger"
)

type Logger interface {
	Info(ctx context.Context, msg string, fields ...zap.Field)
	Error(ctx context.Context, msg string, fields ...zap.Field)
	Debug(ctx context.Context, msg string, fields ...zap.Field)
	Fatal(ctx context.Context, msg string, fields ...zap.Field)
}

type ZapLogger struct {
	log *zap.Logger
}

func LoggerFromContext(ctx context.Context) Logger {
	lg, ok := ctx.Value(LoggerKey).(Logger)

	if !ok || lg == nil {
		return NewLogger("info")
	}

	return lg
}

func (l *ZapLogger) Info(ctx context.Context, msg string, fields ...zap.Field) {
	fields = append(fields,
		zap.String(loggerRequestIDKey, getValue(ctx, loggerRequestIDKey)),
		zap.String(loggerTraceIDKey, getValue(ctx, loggerTraceIDKey)),
	)
	l.log.Info(msg, fields...)
}

func (l *ZapLogger) Error(ctx context.Context, msg string, fields ...zap.Field) {
	fields = append(fields,
		zap.String(loggerRequestIDKey, getValue(ctx, loggerRequestIDKey)),
		zap.String(loggerTraceIDKey, getValue(ctx, loggerTraceIDKey)),
	)
	l.log.Error(msg, fields...)
}

func (l *ZapLogger) Debug(ctx context.Context, msg string, fields ...zap.Field) {
	fields = append(fields,
		zap.String(loggerRequestIDKey, getValue(ctx, loggerRequestIDKey)),
		zap.String(loggerTraceIDKey, getValue(ctx, loggerTraceIDKey)),
	)
	l.log.Debug(msg, fields...)
}

func (l *ZapLogger) Fatal(ctx context.Context, msg string, fields ...zap.Field) {
	fields = append(fields,
		zap.String(loggerRequestIDKey, getValue(ctx, loggerRequestIDKey)),
		zap.String(loggerTraceIDKey, getValue(ctx, loggerTraceIDKey)),
	)
	l.log.Fatal(msg, fields...)
}

func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, loggerRequestIDKey, requestID)
}

func WithTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, loggerTraceIDKey, traceID)
}

func StringField(key, val string) zap.Field {
	return zap.String(key, val)
}

func Float64Field(key string, val float64) zap.Field {
	return zap.Float64(key, val)
}

func Int32Field(key string, val int32) zap.Field {
	return zap.Int32(key, val)
}

func Int64Field(key string, val int64) zap.Field {
	return zap.Int64(key, val)
}

func IntField(key string, val int) zap.Field {
	return zap.Int(key, val)
}

func BoolField(key string, val bool) zap.Field {
	return zap.Bool(key, val)
}

func AnyField(key string, val interface{}) zap.Field {
	return zap.Any(key, val)
}

func ErrorField(err error) zap.Field {
	return zap.Error(err)
}

func getValue(ctx context.Context, key string) string {
	if ctx == nil {
		return "-"
	}

	if val, ok := ctx.Value(key).(string); ok {
		return val
	}

	return "-"
}

func NewLogger(logLevel string) Logger {
	loggerCfg := zap.NewProductionConfig()
	loggerCfg.Level = zap.NewAtomicLevelAt(zap.InfoLevel)

	if logLevel == devLogLevel {
		loggerCfg.Level = zap.NewAtomicLevelAt(zap.DebugLevel)
	}

	logger, err := loggerCfg.Build()

	if err != nil {
		return nil
	}

	defer logger.Sync()

	return &ZapLogger{log: logger}
}
