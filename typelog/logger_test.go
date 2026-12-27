package typelog

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestLoggerLevelOverride(t *testing.T) {
	loggers := RegisteredLoggers
	t.Cleanup(func() { RegisteredLoggers = loggers })
	t.Setenv("WORKER_LOG_LEVEL", "DEBUG")
	t.Setenv("OTHER_LOG_LEVEL", "")

	var out bytes.Buffer
	logger := NewLogger("worker", WithIoWriter(&out), WithLogLevel(LEVEL_ERROR))
	logger.Debug("visible")
	logger.OverrideOption(WithLogLevel(LEVEL_ERROR))
	logger.Warn("hidden")
	if !strings.Contains(out.String(), "visible") || strings.Contains(out.String(), "hidden") {
		t.Fatalf("unexpected log after overrides: %s", out.String())
	}

	out.Reset()
	other := NewLogger("other", WithIoWriter(&out), WithLogLevel(LEVEL_INFO))
	other.Info("visible")
	if out.Len() == 0 {
		t.Fatal("empty environment variable replaced the configured level")
	}
}

func TestLoggerFlagsAndDefaultLevel(t *testing.T) {
	env, present, loggers := Env, envPresent, RegisteredLoggers
	t.Cleanup(func() { Env, envPresent, RegisteredLoggers = env, present, loggers })
	t.Setenv("WORKER_LOG_LEVEL", "")
	t.Setenv("TYPELOG_JSON", "true")
	t.Setenv("TYPELOG_LOG_JSON", "")
	t.Setenv("TYPELOG_FILES", "")
	t.Setenv("TYPELOG_LOG_FILE_SHOWING", "false")
	t.Setenv("TYPELOG_SCOPES", "")
	Env, envPresent = readEnv()

	var out bytes.Buffer
	logger := NewLogger("worker", WithIoWriter(&out), func(l *Logger) {
		l.WithScope("child").Warn("during setup")
	}, WithJsonFormat(false), WithFileShowing(true), WithScope(true))
	if !strings.Contains(out.String(), "during setup") {
		t.Fatal("the default level should allow warnings during setup")
	}
	out.Reset()
	logger.Info("hidden")
	logger.Warn("visible")
	var record map[string]any
	if err := json.Unmarshal(out.Bytes(), &record); err != nil {
		t.Fatalf("expected one JSON record, got %q: %v", out.String(), err)
	}
	if record["msg"] != "visible" || record["scope"] != "worker" || record["file"] != nil {
		t.Fatalf("unexpected log fields: %v", record)
	}
}
