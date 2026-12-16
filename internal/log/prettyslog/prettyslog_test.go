package prettyslog_test

import (
	"bytes"
	"log/slog"
	"oomly/internal/log/prettyslog"
	"strings"
	"testing"

	"github.com/fatih/color"
	"github.com/stretchr/testify/require"
)

func TestChainedAttributesAndGroups(t *testing.T) {
	previous := color.NoColor
	color.NoColor = true
	t.Cleanup(func() { color.NoColor = previous })

	var output bytes.Buffer
	handler := (prettyslog.PrettyHandlerOptions{}).NewPrettyHandler(&output)
	base := slog.New(handler).With("env", "local")
	server := base.With("component", "http").WithGroup("request").With("id", "abc")
	server.WithGroup("response").Info("completed", "status", 200)
	base.Info("other")

	logs := output.String()
	first, second, found := strings.Cut(logs, "\n[")
	require.True(t, found)
	fields := first[strings.IndexByte(first, '{'):]
	require.Contains(t, fields, `"env": "local"`)
	require.Contains(t, fields, `"component": "http"`)
	require.Contains(t, fields, `"request": {
    "id": "abc",
    "response": {
      "status": 200
    }
  }`)
	require.Contains(t, second, `"env": "local"`)
	require.NotContains(t, second, `"request"`)
}
