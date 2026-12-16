package prettyslog

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	stdlog "log"
	"log/slog"
	"os"
	"runtime"
	"slices"

	"github.com/fatih/color"
)

type PrettyHandlerOptions struct {
	SlogOpts *slog.HandlerOptions
}

type PrettyHandler struct {
	slog.Handler
	logger *stdlog.Logger
	attrs  []scopedAttrs
	groups []string
}

type scopedAttrs struct {
	depth int
	attrs []slog.Attr
}

func (opts PrettyHandlerOptions) NewPrettyHandler(out io.Writer) *PrettyHandler {
	h := &PrettyHandler{
		Handler: slog.NewJSONHandler(out, opts.SlogOpts),
		logger:  stdlog.New(out, "", 0),
	}

	return h
}

func (h *PrettyHandler) Handle(_ context.Context, r slog.Record) error {
	level := r.Level.String() + ":"

	switch r.Level {
	case slog.LevelDebug:
		level = color.MagentaString(level)
	case slog.LevelInfo:
		level = color.BlueString(level)
	case slog.LevelWarn:
		level = color.YellowString(level)
	case slog.LevelError:
		level = color.RedString(level)
	}

	fields := make(map[string]any, r.NumAttrs()+1)
	fields["timestamp"] = r.Time.Format("2006-01-02T15:04:05Z07:00")

	if r.PC != 0 {
		frame, _ := runtime.CallersFrames([]uintptr{r.PC}).Next()
		fields["source"] = map[string]string{
			"loc": fmt.Sprintf("%s:%d", frame.File, frame.Line),
			"fn":  frame.Function,
		}
	}

	for _, entry := range h.attrs {
		addAttrs(fields, h.groups[:entry.depth], entry.attrs)
	}
	attrs := make([]slog.Attr, 0, r.NumAttrs())
	r.Attrs(func(a slog.Attr) bool {
		attrs = append(attrs, a)
		return true
	})
	addAttrs(fields, h.groups, attrs)

	b, err := json.MarshalIndent(fields, "", "  ")
	if err != nil {
		return err
	}

	timeStr := r.Time.Format("[15:04:05]")
	timeStr = color.WhiteString(timeStr)
	msg := color.WhiteString(r.Message)

	h.logger.Println(
		timeStr,
		level,
		msg,
		color.HiBlackString(string(b)),
	)

	return nil
}

func addAttrs(fields map[string]any, groups []string, attrs []slog.Attr) {
	if len(groups) > 0 {
		group, ok := fields[groups[0]].(map[string]any)
		if !ok {
			group = make(map[string]any)
		}
		addAttrs(group, groups[1:], attrs)
		if len(group) > 0 {
			fields[groups[0]] = group
		}
		return
	}
	for _, attr := range attrs {
		value := attr.Value.Resolve()
		if value.Kind() == slog.KindGroup {
			if attr.Key == "" {
				addAttrs(fields, nil, value.Group())
			} else {
				addAttrs(fields, []string{attr.Key}, value.Group())
			}
		} else if !attr.Equal(slog.Attr{}) {
			fields[attr.Key] = value.Any()
		}
	}
}

func (h *PrettyHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	clone := *h
	clone.attrs = append(slices.Clone(h.attrs), scopedAttrs{depth: len(h.groups), attrs: slices.Clone(attrs)})
	return &clone
}

func (h *PrettyHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	clone := *h
	clone.groups = append(slices.Clone(h.groups), name)
	return &clone
}

func Init() *slog.Logger {
	opts := PrettyHandlerOptions{
		SlogOpts: &slog.HandlerOptions{
			Level:     slog.LevelDebug,
			AddSource: true,
		},
	}

	prettyHandler := opts.NewPrettyHandler(os.Stdout)

	return slog.New(prettyHandler)
}
