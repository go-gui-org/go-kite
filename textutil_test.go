package main

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/go-gui-org/go-gui/gui"
)

func TestSanitizeText(t *testing.T) {
	in := "hello\x00 world this_is_a_very_long_token_that_should_be_truncated"
	got := sanitizeText(in)
	if got == in {
		t.Fatalf("expected sanitize to modify input")
	}
	if got != "hello world this_is_a_very_long_..." {
		t.Fatalf("unexpected sanitize output: %q", got)
	}
}

func TestIndexesInString(t *testing.T) {
	s := "a😀b"
	if !indexesInString(s, 1, 5) {
		t.Fatalf("expected valid UTF-8 boundaries")
	}
	if indexesInString(s, 2, 5) {
		t.Fatalf("expected invalid start boundary")
	}
	if indexesInString(s, 1, 4) {
		t.Fatalf("expected invalid end boundary")
	}
}

func TestSanitizeTextPreservesUTF8(t *testing.T) {
	in := strings.Repeat("😀", 40)
	got := sanitizeText(in)
	if !utf8.ValidString(got) {
		t.Fatalf("expected valid UTF-8 output, got %q", got)
	}
	want := strings.Repeat("😀", 20) + "..."
	if got != want {
		t.Fatalf("unexpected sanitize output: got %q want %q", got, want)
	}
}

func TestIsSafeURI(t *testing.T) {
	if !isSafeURI("https://example.com") {
		t.Fatal("https should be safe")
	}
	if !isSafeURI("HTTP://example.com") {
		t.Fatal("uppercase scheme should be safe")
	}
	if isSafeURI("javascript:alert(1)") {
		t.Fatal("javascript URI should be unsafe")
	}
}

// A font step moves the body size and the sizes derived from it. A step past
// the limit changes nothing.
func TestChangeFontSize(t *testing.T) {
	w := gui.NewWindow(gui.WindowCfg{})
	before := w.Theme()
	body := before.Cfg.TextStyleDef.Size

	changeFontSize(2, 4, 30, w)
	after := w.Theme()
	if got := after.Cfg.TextStyleDef.Size; got != body+2 {
		t.Errorf("body size = %v, want %v", got, body+2)
	}
	if got, old := after.TextStyleDisplay.Size, before.TextStyleDisplay.Size; got <= old {
		t.Errorf("display size = %v, want more than %v", got, old)
	}

	changeFontSize(100, 4, 30, w)
	if got := w.Theme().Cfg.TextStyleDef.Size; got != body+2 {
		t.Errorf("out of range step: body size = %v, want %v", got, body+2)
	}
}

// Kite starts at 13 pt, the body size of native macOS apps, not at the go-gui
// default of 14 pt. The home directory is a temporary directory, so OnInit finds
// no session and starts no network loop. os.UserHomeDir reads HOME on Unix and
// USERPROFILE on Windows, so the test sets both.
func TestStartupFontSize(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	cfg := kiteWindowCfg(&App{})
	w := gui.NewWindow(cfg)
	cfg.OnInit(w)
	if got := w.Theme().Cfg.TextStyleDef.Size; got != 13 {
		t.Errorf("body size = %v, want 13", got)
	}
}
