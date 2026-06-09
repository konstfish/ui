package kf_test

import (
	"testing"

	"github.com/konstfish/ui/themes/kf"
)

func TestHorizontalRule(t *testing.T) {
	// hr is a void element.
	if got, want := render(t, kf.HorizontalRule()), "<hr>"; got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestVerticalRule(t *testing.T) {
	// vr is not a void element, so it gets a closing tag.
	if got, want := render(t, kf.VerticalRule()), "<vr></vr>"; got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestHeaderBarWithLinks(t *testing.T) {
	logo := kf.Text("logo")
	links := []kf.KeyValue{
		{Key: "Home", Value: "/"},
		{Key: "About", Value: "/about"},
	}
	el := kf.HeaderBar(logo, links)
	want := `<header><div class="content"><span>logo</span><nav>` +
		`<a href="/">Home</a><a href="/about">About</a></nav></div></header>`
	if got := render(t, el); got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestHeaderBarWithoutLinks(t *testing.T) {
	el := kf.HeaderBar(kf.Text("logo"), nil)
	want := `<header><div class="content"><span>logo</span></div></header>`
	if got := render(t, el); got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestAppBody(t *testing.T) {
	el := kf.AppBody()
	if got, want := render(t, el), `<main id="app"></main>`; got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestFooterSimple(t *testing.T) {
	el := kf.FooterSimple("© 2026")
	// FooterSimple wraps the text in a Text span, which escapes content.
	want := "<footer><span>© 2026</span></footer>"
	if got := render(t, el); got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}
