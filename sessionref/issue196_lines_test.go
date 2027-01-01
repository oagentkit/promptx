package sessionref

import (
	"strings"
	"testing"
	"time"
)

// #196 Bounds.MaxLines 行边界与 conversation 包同口径：LF/CRLF/裸 CR/
// U+0085(NEL)/U+2028(LS)/U+2029(PS) 都计行，截断取前 n 行且不携带行终止符。
func TestMaxLinesUnicodeAndCRBounds(t *testing.T) {
	at := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	exp := at.Add(time.Minute)
	sizes := []struct {
		name string
		sep  string
	}{
		{"LF", "\n"},
		{"CRLF", "\r\n"},
		{"裸CR", "\r"},
		{"NEL", "\u0085"},
		{"LS", "\u2028"},
		{"PS", "\u2029"},
	}
	for _, sz := range sizes {
		t.Run(sz.name, func(t *testing.T) {
			body := "a" + sz.sep + "b" + sz.sep + "c"
			r, err := Capture("s", 1, at, exp, body, Bounds{MaxLines: 1})
			if err != nil {
				t.Fatal(err)
			}
			if !r.Truncated {
				t.Fatalf("MaxLines=1 应截断 %q", body)
			}
			if r.Body != "a" {
				t.Fatalf("Body = %q，期望首行 a（不带行终止符）", r.Body)
			}
			if r.OriginalBytes != len(body) {
				t.Fatalf("OriginalBytes = %d，期望 %d", r.OriginalBytes, len(body))
			}

			r2, err := Capture("s", 1, at, exp, body, Bounds{MaxLines: 2})
			if err != nil {
				t.Fatal(err)
			}
			if !r2.Truncated {
				t.Fatalf("MaxLines=2 应截断 3 行正文 %q", body)
			}
			if want := "a" + sz.sep + "b"; r2.Body != want {
				t.Fatalf("Body = %q，期望 %q", r2.Body, want)
			}
		})
	}
}

// CRLF 行终止符不得把 \r 残留在截断结果尾部；混合行终止符按同一口径计行。
func TestMaxLinesNoStrayCRAndMixedBounds(t *testing.T) {
	at := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	exp := at.Add(time.Minute)
	r, err := Capture("s", 1, at, exp, "a\r\nb\r\nc", Bounds{MaxLines: 1})
	if err != nil {
		t.Fatal(err)
	}
	if r.Body != "a" {
		t.Fatalf("CRLF 截断残留 \\r 或未截断：Body = %q", r.Body)
	}
	if !r.Truncated {
		t.Fatal("CRLF 三行 MaxLines=1 应标 Truncated")
	}

	body := "a\r\nb\u2028c\rd"
	r2, err := Capture("s", 1, at, exp, body, Bounds{MaxLines: 2})
	if err != nil {
		t.Fatal(err)
	}
	if want := "a\r\nb"; r2.Body != want || !r2.Truncated {
		t.Fatalf("混合行边界 MaxLines=2：Body=%q truncated=%v，期望 %q / true", r2.Body, r2.Truncated, want)
	}
}

// 既有 LF 语义与尾随终止符兼容："a\n" 是 1 行（不误报截断），"" 是 0 行。
func TestMaxLinesTrailingTerminatorCompat(t *testing.T) {
	at := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	exp := at.Add(time.Minute)
	r, err := Capture("s", 1, at, exp, "a\n", Bounds{MaxLines: 1})
	if err != nil {
		t.Fatal(err)
	}
	if r.Truncated || r.Body != "a\n" {
		t.Fatalf("尾随终止符不应多计一行：Body=%q truncated=%v", r.Body, r.Truncated)
	}
	if strings.TrimSpace(r.Body) == "" {
		t.Fatal("对照失真")
	}
}
