package kf_test

import (
	"testing"

	"github.com/konstfish/ui/themes/kf"
)

func TestButton(t *testing.T) {
	if got, want := render(t, kf.Button("Click")), "<button>Click</button>"; got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestButtonDanger(t *testing.T) {
	el := kf.ButtonDanger("Delete")
	if got, want := render(t, el), `<button class="danger">Delete</button>`; got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestButtonIcon(t *testing.T) {
	el := kf.ButtonIcon("Save", "/save.svg")
	// The icon image is a child, rendered before the text content.
	want := `<button><img class="icon" src="/save.svg">Save</button>`
	if got := render(t, el); got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestInput(t *testing.T) {
	el := kf.Input("Enter name")
	// input is a void element; attributes render in sorted key order.
	want := `<input placeholder="Enter name" type="text">`
	if got := render(t, el); got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestDropdown(t *testing.T) {
	el := kf.Dropdown([]string{"one", "two", "three"})
	want := "<select><option>one</option><option>two</option><option>three</option></select>"
	if got := render(t, el); got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestDropdownEmpty(t *testing.T) {
	if got, want := render(t, kf.Dropdown(nil)), "<select></select>"; got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}
