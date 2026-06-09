package kf_test

import (
	"testing"

	"github.com/konstfish/ui/themes/kf"
)

func TestPlaceholder(t *testing.T) {
	el := kf.Placeholder("/fragment")
	// Attributes render in sorted key order: hx-get, hx-swap, hx-trigger.
	want := `<span hx-get="/fragment" hx-swap="outerHTML" hx-trigger="load"></span>`
	if got := render(t, el); got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}
