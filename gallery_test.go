package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/konstfish/ui/themes/kf"
)

func TestNewServer(t *testing.T) {
	s := NewServer(":9090")
	if s.port != ":9090" {
		t.Errorf("expected port :9090, got %q", s.port)
	}
	if s.components == nil {
		t.Error("components map should be initialized")
	}
	if len(s.componentOrder) != 0 {
		t.Errorf("expected empty componentOrder, got %v", s.componentOrder)
	}
}

func TestRegisterComponent(t *testing.T) {
	s := NewServer(":8080")
	s.RegisterComponent("Text", `kf.Text("hi")`, kf.Text, "hi")
	s.RegisterComponent("Button", `kf.Button("go")`, kf.Button, "go")

	if got := len(s.components); got != 2 {
		t.Fatalf("expected 2 components, got %d", got)
	}

	// Registration order is preserved for deterministic page layout.
	want := []string{"Text", "Button"}
	for i, name := range want {
		if s.componentOrder[i] != name {
			t.Errorf("componentOrder[%d] = %q, want %q", i, s.componentOrder[i], name)
		}
	}

	info, ok := s.components["Text"]
	if !ok {
		t.Fatal("Text component not found")
	}
	if info.FunctionString != `kf.Text("hi")` {
		t.Errorf("unexpected FunctionString: %q", info.FunctionString)
	}
}

func TestGeneratePage(t *testing.T) {
	s := NewServer(":8080")
	s.RegisterComponent("Text", `kf.Text("hi")`, kf.Text, "hi")

	result, err := s.generatePage().Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantContains := []string{
		"<title>konstfish/ui Gallery</title>",
		`id="comp-Text"`, // registered component gets a slot
		`hx-get="/Text"`, // placeholder wired to the component endpoint
		`language-go`,    // source code block
		"<footer>",       // footer present
	}
	for _, sub := range wantContains {
		if !strings.Contains(result, sub) {
			t.Errorf("generated page missing %q", sub)
		}
	}
}

func TestHandleComponent(t *testing.T) {
	s := NewServer(":8080")
	s.RegisterComponent("Text", `kf.Text("Hello")`, kf.Text, "Hello")

	handler := s.handleComponent(s.components["Text"])

	req := httptest.NewRequest(http.MethodGet, "/Text", nil)
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}
	if got, want := rec.Body.String(), "<span>Hello</span>"; got != want {
		t.Errorf("expected body %q, got %q", want, got)
	}
}

func TestHandleComponentWithMultipleArgs(t *testing.T) {
	s := NewServer(":8080")
	s.RegisterComponent("Link", `kf.Link("home", "/")`, kf.Link, "home", "/")

	handler := s.handleComponent(s.components["Link"])

	req := httptest.NewRequest(http.MethodGet, "/Link", nil)
	rec := httptest.NewRecorder()
	handler(rec, req)

	if got, want := rec.Body.String(), `<a href="/">home</a>`; got != want {
		t.Errorf("expected body %q, got %q", want, got)
	}
}
