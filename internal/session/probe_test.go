package session

import (
	"strings"
	"testing"
)

func TestProbePreview(t *testing.T) {
	for _, tt := range []struct{ name, text string }{
		{"empty", ""},
		{"short ASCII", "hello"},
		{"100 ASCII", strings.Repeat("a", 100)},
		{"150 ASCII", strings.Repeat("a", 150)},
		{"60 of U+00E9", strings.Repeat("é", 60)},
		{"99 a then U+00E9", strings.Repeat("a", 99) + "é tail"},
		{"40 of U+65E5", strings.Repeat("日", 40)},
		{"2 a then 30 emoji", "aa" + strings.Repeat("😀", 30)},
		{"98 a, e, combining accent", strings.Repeat("a", 98) + "e\u0301 tail"},
		{"95 a then a joined emoji", strings.Repeat("a", 95) + "👨\u200d👩 tail"},
	} {
		t.Setenv("HOME", t.TempDir())
		tm, err := CreateTreeSession(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		_, _ = tm.AppendMessage(newTestMessage(tt.text))
		path := tm.GetFilePath()
		_ = tm.Close()
		info, err := extractSessionInfo(path)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("PROBE %s | %+q", tt.name, info.FirstMessage)
	}
}
