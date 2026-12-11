package ui

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/style"
)

type primaryTestHost struct {
	*testHost
	offers []string
}

func (h *primaryTestHost) primarySelection() primarySelectionSurface { return h }

func (h *primaryTestHost) SetPrimarySelection(text string) {
	h.offers = append(h.offers, text)
}

func TestPrimarySelectionTextInput(t *testing.T) {
	var password = NewSignal(false)
	tt := NewTester(func() {
		TextInput(NewSignal("a世🙂")).Password(password).Label("field").AutoFocus()
	}, 300, 100)
	h := &primaryTestHost{testHost: tt.h}
	tt.e.host = h
	tt.SetClipboard("clipboard")
	tt.Key(Cmd, KeyA)
	tt.Frame()
	tt.Frame()
	if !slices.Equal(h.offers, []string{"a世🙂"}) {
		t.Fatalf("PRIMARY offers = %q", h.offers)
	}
	if got := tt.Clipboard(); got != "clipboard" {
		t.Fatalf("selection changed CLIPBOARD to %q", got)
	}
	password.Set(true)
	tt.Frame()
	tt.Key(Cmd, KeyA)
	tt.Frame()
	if !slices.Equal(h.offers, []string{"a世🙂", ""}) {
		t.Fatalf("PRIMARY offers after masking the input = %q", h.offers)
	}
}

func TestPrimarySelectionSelectableText(t *testing.T) {
	tt := NewTester(func() {
		Column().Selectable().Style(style.Padding(20), style.Gap(12)).Children(func() {
			Text("First")
			Text("Second")
		})
	}, 300, 100)
	h := &primaryTestHost{testHost: tt.h}
	tt.e.host = h
	tt.SetClipboard("clipboard")
	selectBetween(t, tt, "First", 2, "Second", 3)
	if n := len(h.offers); n == 0 || h.offers[n-1] != "rst\nSec" {
		t.Fatalf("PRIMARY offers = %q", h.offers)
	}
	if got := tt.Clipboard(); got != "clipboard" {
		t.Fatalf("selection changed CLIPBOARD to %q", got)
	}
}
