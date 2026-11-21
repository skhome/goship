package cli

import (
	"image/color"
	"io"
	"log/slog"

	"charm.land/lipgloss/v2"
	"charm.land/log/v2"
)

type LogLevelType log.Level

func (l *LogLevelType) String() string {
	return log.Level(*l).String()
}

func (l *LogLevelType) Set(v string) error {
	lvl, err := log.ParseLevel(v)
	if err != nil {
		return err
	}
	*l = LogLevelType(lvl)
	return nil
}

func (l *LogLevelType) Type() string {
	return "level"
}

// InitializeLogging creates the underlying logger exactly once,
// configured with the current LogLevel. Subsequent calls are no-ops.
func (s *EnvSettings) InitializeLogging(w io.Writer) {
	s.logOnce.Do(func() {
		logger := log.New(w)
		logger.SetLevel(log.Level(s.LogLevel))
		logger.SetReportTimestamp(false)
		logger.SetReportCaller(false)
		logger.SetStyles(styles())
		s.logger = logger
	})
}

// Logger returns a new [slog.Logger] backed by the shared logger.
func (s *EnvSettings) Logger() *slog.Logger {
	return slog.New(s.logger)
}

// LoggerWith returns a new [slog.Logger] derived from the shared logger
// with the given key/value fields added.
func (s *EnvSettings) LoggerWith(keyvals ...any) *slog.Logger {
	return slog.New(s.logger.With(keyvals...))
}

func styles() *log.Styles {
	faint := func(col color.Color) lipgloss.Style {
		return lipgloss.NewStyle().Foreground(col).Faint(true)
	}
	dot := func(col color.Color) lipgloss.Style {
		return lipgloss.NewStyle().SetString("•").Foreground(col)
	}

	return &log.Styles{
		Message:   lipgloss.NewStyle().UnsetAlign().Width(32),
		Key:       faint(lipgloss.White),
		Value:     lipgloss.NewStyle(),
		Separator: faint(lipgloss.White),
		Levels: map[log.Level]lipgloss.Style{
			log.DebugLevel: dot(lipgloss.Cyan),
			log.InfoLevel:  dot(lipgloss.BrightGreen),
			log.WarnLevel:  dot(lipgloss.BrightYellow),
			log.ErrorLevel: dot(lipgloss.BrightRed),
		},
	}
}
