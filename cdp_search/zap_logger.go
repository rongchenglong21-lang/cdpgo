package cdp_search

import "go.uber.org/zap"

type zapLogger struct {
	s *zap.SugaredLogger
}

func (z *zapLogger) Debug(msg string, kv ...any) { z.s.Debugw(msg, kv...) }
func (z *zapLogger) Info(msg string, kv ...any)  { z.s.Infow(msg, kv...) }
func (z *zapLogger) Warn(msg string, kv ...any)  { z.s.Warnw(msg, kv...) }
func (z *zapLogger) Error(msg string, kv ...any) { z.s.Errorw(msg, kv...) }

// NewZapLogger creates a Logger backed by zap.
// Falls back to NopLogger if zap initialization fails.
func NewZapLogger() Logger {
	l, err := zap.NewProduction()
	if err != nil {
		return NopLogger()
	}
	return &zapLogger{s: l.Sugar()}
}
