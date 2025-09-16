package logger

import (
	"gopkg.in/natefinch/lumberjack.v2"
	"log/slog"
	"strings"
	"time"
)

func parseLogLevel(levelStr string) slog.Level {
	switch strings.ToUpper(levelStr) {
	case "DEBUG":
		return slog.LevelDebug
	case "INFO":
		return slog.LevelInfo
	case "WARN", "WARNING":
		return slog.LevelWarn
	case "ERROR":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func SetUpRotatingLogger(logFile string, logLevel string) *slog.Logger {
	logRotator := &lumberjack.Logger{
		Filename:   logFile,
		MaxSize:    500,
		MaxBackups: 30,
		MaxAge:     30,
		Compress:   true,
		LocalTime:  true,
	}
	textHandler := slog.NewTextHandler(logRotator, &slog.HandlerOptions{
		Level: parseLogLevel(logLevel),
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				a.Value = slog.StringValue(time.Now().Format("2006-01-02 15:04:05.000"))
			}
			return a
		},
	})
	logger := slog.New(textHandler)
	return logger
}
