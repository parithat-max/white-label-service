package log

import (
	"github.com/rs/zerolog"
	"go.uber.org/fx/fxevent"
)

// FXLogger forwards only error-level fx events to zerolog. Verbose wiring
// traces are suppressed; startup failures stay visible.
type FXLogger struct {
	Log zerolog.Logger
}

func (l *FXLogger) LogEvent(event fxevent.Event) {
	switch e := event.(type) {
	case *fxevent.OnStartExecuted:
		if e.Err != nil {
			l.Log.Error().Err(e.Err).Str("hook", e.FunctionName).Msg("fx: OnStart hook failed")
		}
	case *fxevent.OnStopExecuted:
		if e.Err != nil {
			l.Log.Error().Err(e.Err).Str("hook", e.FunctionName).Msg("fx: OnStop hook failed")
		}
	case *fxevent.Provided:
		if e.Err != nil {
			l.Log.Error().Err(e.Err).Msg("fx: provide error")
		}
	case *fxevent.Invoked:
		if e.Err != nil {
			l.Log.Error().Err(e.Err).Str("function", e.FunctionName).Msg("fx: invoke error")
		}
	case *fxevent.Started:
		if e.Err != nil {
			l.Log.Error().Err(e.Err).Msg("fx: app failed to start")
		}
	case *fxevent.Stopped:
		if e.Err != nil {
			l.Log.Error().Err(e.Err).Msg("fx: app failed to stop")
		}
	}
}