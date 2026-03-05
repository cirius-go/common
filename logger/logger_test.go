package logger

import (
	"bytes"
	"strings"
	"testing"
)

func TestNew_Output(t *testing.T) {
	var buf bytes.Buffer
	l := New(&buf, FormatText, LevelInfo)
	testMsg := "test log message"
	l.Info(testMsg)

	if !strings.Contains(buf.String(), testMsg) {
		t.Errorf("expected log output to contain %q, but got %q (likely it was sent to os.Stdout instead)", testMsg, buf.String())
	}
}
