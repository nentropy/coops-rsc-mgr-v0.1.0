package logger

import (
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Logger wraps zap logger with additional functionality
type Logger struct {
	zap *zap.Logger
}

// NewLogger creates a new logger with the specified level
func NewLogger(level string) *Logger {
	config := zap.NewProductionConfig()
	config.Level = zap.NewAtomicLevelAt(parseLevel(level))
	config.EncoderConfig.TimeKey = "timestamp"
	config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	config.EncoderConfig.CallerKey = "caller"
	config.EncoderConfig.EncodeCaller = zapcore.ShortCallerEncoder
	
	zapLogger, err := config.Build()
	if err != nil {
		// Fallback to development logger if production config fails
		zapLogger, _ = zap.NewDevelopment()
	}
	
	return &Logger{zap: zapLogger}
}

// parseLevel parses log level string to zap level
func parseLevel(level string) zapcore.Level {
	switch level {
	case "debug":
		return zap.DebugLevel
	case "info":
		return zap.InfoLevel
	case "warn", "warning":
		return zap.WarnLevel
	case "error":
		return zap.ErrorLevel
	case "fatal":
		return zap.FatalLevel
	default:
		return zap.InfoLevel
	}
}

// LogRequest logs HTTP request information
func (l *Logger) LogRequest(method, path string, statusCode int, duration time.Duration, traceID string) {
	fields := []zap.Field{
		zap.String("method", method),
		zap.String("path", path),
		zap.Int("status_code", statusCode),
		zap.Duration("duration", duration),
	}
	
	if traceID != "" {
		fields = append(fields, zap.String("trace_id", traceID))
	}
	
	l.zap.Info("http_request", fields...)
}

// Debug logs a debug message
func (l *Logger) Debug(msg string, keysAndValues ...interface{}) {
	l.zap.Debug(msg, l.convertFields(keysAndValues...)...)
}

// Info logs an info message
func (l *Logger) Info(msg string, keysAndValues ...interface{}) {
	l.zap.Info(msg, l.convertFields(keysAndValues...)...)
}

// Warn logs a warning message
func (l *Logger) Warn(msg string, keysAndValues ...interface{}) {
	l.zap.Warn(msg, l.convertFields(keysAndValues...)...)
}

// Error logs an error message
func (l *Logger) Error(msg string, keysAndValues ...interface{}) {
	l.zap.Error(msg, l.convertFields(keysAndValues...)...)
}

// Fatal logs a fatal message and exits
func (l *Logger) Fatal(msg string, keysAndValues ...interface{}) {
	l.zap.Fatal(msg, l.convertFields(keysAndValues...)...)
}

// With creates a child logger with additional fields
func (l *Logger) With(keysAndValues ...interface{}) *Logger {
	return &Logger{zap: l.zap.With(l.convertFields(keysAndValues...)...)}
}

// Close flushes any buffered log entries
func (l *Logger) Close() error {
	return l.zap.Sync()
}

// convertFields converts key-value pairs to zap fields
func (l *Logger) convertFields(keysAndValues ...interface{}) []zap.Field {
	if len(keysAndValues)%2 != 0 {
		// If odd number of arguments, ignore the last one
		keysAndValues = keysAndValues[:len(keysAndValues)-1]
	}
	
	fields := make([]zap.Field, 0, len(keysAndValues)/2)
	for i := 0; i < len(keysAndValues); i += 2 {
		key := keysAndValues[i]
		value := keysAndValues[i+1]
		
		keyStr, ok := key.(string)
		if !ok {
			continue
		}
		
		fields = append(fields, zap.Any(keyStr, value))
	}
	
	return fields
}
