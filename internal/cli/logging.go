package cli

import (
	"image/color"
	"io"
	"log/slog"

	"charm.land/lipgloss/v2"
	"charm.land/log/v2"
)

type Logger interface {
	IsVerbose() bool
	Logger() *slog.Logger
}

var _ Logger = (*EnvSettings)(nil)

// initializeLogging creates the underlying logger, configured with the
// current verbosity: debug when verbose is set, info otherwise.
func (s *EnvSettings) initializeLogging(w io.Writer) {
	logger := log.New(w)
	level := log.InfoLevel
	if s.verbose {
		level = log.DebugLevel
	}
	logger.SetLevel(level)
	logger.SetReportTimestamp(false)
	logger.SetReportCaller(false)
	logger.SetStyles(styles())
	s.log = logger
}

func (s *EnvSettings) IsVerbose() bool {
	return s.verbose
}

// Logger returns a new [slog.Logger] backed by the shared logger.
func (s *EnvSettings) Logger() *slog.Logger {
	return slog.New(s.log)
}

// LoggerWith returns a new [slog.Logger] derived from the shared logger
// with the given key/value fields added.
func (s *EnvSettings) LoggerWith(keyvals ...any) *slog.Logger {
	return slog.New(s.log.With(keyvals...))
}

func styles() *log.Styles {
	faint := func(col color.Color) lipgloss.Style {
		return lipgloss.NewStyle().Foreground(col).Faint(true)
	}

	return &log.Styles{
		Message:   lipgloss.NewStyle().Width(60).Bold(true),
		Key:       faint(lipgloss.White),
		Value:     lipgloss.NewStyle(),
		Separator: faint(lipgloss.White),
		Levels: map[log.Level]lipgloss.Style{
			log.DebugLevel: lipgloss.NewStyle().SetString("   •").Foreground(lipgloss.White).Faint(true).Bold(true),
			log.InfoLevel:  lipgloss.NewStyle().SetString(" •").Foreground(lipgloss.BrightBlue).Bold(true),
			log.WarnLevel:  lipgloss.NewStyle().SetString(" •").Foreground(lipgloss.BrightYellow).Bold(true),
			log.ErrorLevel: lipgloss.NewStyle().SetString(" ✕").Foreground(lipgloss.BrightRed).Bold(true),
		},
	}
}
