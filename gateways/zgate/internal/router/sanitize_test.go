package router

import (
	"encoding/json"
	"strings"
	"testing"
)

const bar = "\x7c" // 竖线，测试里拼标记用，避免源码里出现完整控制符

func marker(name string) string { return "<" + bar + name + bar + ">" }

func TestSanitizeControlMarkers(t *testing.T) {
	body := `{"model":"x","messages":[{"role":"assistant","content":"用 ` + marker("im_start") + ` 开头，然后 ` + marker("DSML") + ` 写调用"}]}`
	out, n := SanitizeControlMarkers([]byte(body))
	if n != 2 {
		t.Fatalf("want 2 markers, got %d", n)
	}
	if strings.Contains(string(out), marker("DSML")) || strings.Contains(string(out), marker("im_start")) {
		t.Fatalf("marker survived: %q", string(out))
	}
	if !json.Valid(out) {
		t.Fatalf("sanitized body is not valid json: %q", string(out))
	}
	if !strings.Contains(string(out), "写调用") || !strings.Contains(string(out), "\u200b") {
		t.Fatalf("content lost or no zero-width inserted: %q", string(out))
	}

	// 幂等：已消毒的 body 再跑一次不应继续变形
	out2, n2 := SanitizeControlMarkers(out)
	if n2 != 0 || string(out2) != string(out) {
		t.Fatalf("not idempotent: n=%d same=%v", n2, string(out2) == string(out))
	}
}

func TestSanitizeLeavesOrdinaryAngles(t *testing.T) {
	plain := "a < b && c > d; <div>x</div>; x <| y; 100 <| 200"
	out, n := SanitizeControlMarkers([]byte(plain))
	if n != 0 {
		t.Fatalf("false positive: %d", n)
	}
	if string(out) != plain {
		t.Fatalf("plain text changed: %q", string(out))
	}
}

func TestSanitizeFullWidthMarker(t *testing.T) {
	fw := "<" + "\uff5c" + "im_start" + "\uff5c" + ">"
	out, n := SanitizeControlMarkers([]byte(fw))
	if n != 1 {
		t.Fatalf("want 1, got %d", n)
	}
	if strings.Contains(string(out), fw) {
		t.Fatalf("full-width marker survived")
	}
}

func TestSanitizeEmptyAndNoMarker(t *testing.T) {
	if out, n := SanitizeControlMarkers(nil); n != 0 || len(out) != 0 {
		t.Fatalf("nil: n=%d out=%q", n, string(out))
	}
	if out, n := SanitizeControlMarkers([]byte(`{"a":1}`)); n != 0 || string(out) != `{"a":1}` {
		t.Fatalf("no-marker body changed")
	}
}
