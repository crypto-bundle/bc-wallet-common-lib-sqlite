package sqlite

import "log/slog"

var _ loggerBuilderService = (*defaultLogBuilder)(nil)

type defaultLogBuilder struct {
}

func (s *defaultLogBuilder) NewSlogLoggerEntry(fields ...any) *slog.Logger {
	return slog.Default().With(fields...)
}
func (s *defaultLogBuilder) NewSlogNamedLoggerEntry(named string, fields ...any) *slog.Logger {
	return slog.Default().WithGroup(named).With(fields...)
}
func (s *defaultLogBuilder) NewSlogLoggerEntryWithFields(fields ...slog.Attr) *slog.Logger {
	args := make([]any, len(fields))
	for i, field := range fields {
		args[i] = field
	}

	return slog.Default().With(args...)
}

func NewDefaultSQLiteLoggerBuilder() *defaultLogBuilder {
	return &defaultLogBuilder{}
}
