package logger

import (
	"fmt"
	"log/slog"
	"os"
)

type Logger struct {
	*slog.Logger
}

func New(logLevel slog.Level) Logger {
	return Logger{
		slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: logLevel,
			ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
				if a.Key == slog.TimeKey {
					return slog.Attr{Key: "timestamp", Value: a.Value}
				}

				if a.Key == slog.LevelKey {
					// https://en.wikipedia.org/wiki/Syslog#Severity_level
					level := 0
					switch a.Value.Any().(slog.Level) {
					case slog.LevelError:
						level = 3
					case slog.LevelWarn:
						level = 4
					case slog.LevelInfo:
						level = 6
					}
					return slog.Attr{Key: "severity", Value: slog.IntValue(level)}
				}

				if a.Key == slog.MessageKey {
					return slog.Attr{Key: "message", Value: a.Value}
				}

				return a
			},
		})),
	}
}

func (l Logger) Info(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	l.Logger.Info(msg)
}

func (l Logger) Error(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	l.Logger.Error(msg)
}
