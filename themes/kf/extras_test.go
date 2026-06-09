package kf_test

import (
	"testing"

	"github.com/konstfish/ui/themes/kf"
)

func TestSpinnerNoText(t *testing.T) {
	el := kf.Spinner("")
	want := `<span><span class="spinner"></span></span>`
	if got := render(t, el); got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestSpinnerWithText(t *testing.T) {
	el := kf.Spinner("Loading")
	// The inner spinner span (child) renders before the text content.
	want := `<span><span class="spinner"></span> Loading</span>`
	if got := render(t, el); got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}
