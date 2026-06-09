package ui_test

import (
	"bytes"
	"testing"

	ui "github.com/konstfish/ui/core"
)

func TestBasicTag(t *testing.T) {
	el := ui.NewElement("div").
		AddClass("foo").
		SetAttribute("id", "test")

	result, err := el.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := `<div class="foo" id="test"></div>`
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestContentInTag(t *testing.T) {
	el := ui.NewElement("p").
		SetContent("Hello World")

	result, err := el.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := "<p>Hello World</p>"
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestAddClasses(t *testing.T) {
	el := ui.NewElement("div").
		AddClass("a").
		AddClasses("b", "c")

	result, err := el.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := `<div class="a b c"></div>`
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestIdChange(t *testing.T) {
	el := ui.NewElement("div").
		SetId("test")

	el.SetId("test2")

	result, err := el.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := `<div id="test2"></div>`
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestNestedComponents(t *testing.T) {
	el := ui.NewElement("div").
		AddChild(
			ui.NewElement("span").
				SetContent("Child"),
		)

	result, err := el.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := "<div><span>Child</span></div>"
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestWriteTo(t *testing.T) {
	el := ui.NewElement("div").
		AddClass("test").
		SetContent("hello")

	var buf bytes.Buffer
	n, err := el.WriteTo(&buf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := `<div class="test">hello</div>`
	if buf.String() != expected {
		t.Errorf("expected %q, got %q", expected, buf.String())
	}
	if n != int64(len(expected)) {
		t.Errorf("expected %d bytes written, got %d", len(expected), n)
	}

	// Verify WriteTo and Render produce identical output
	rendered, err := el.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if buf.String() != rendered {
		t.Errorf("WriteTo and Render differ: %q vs %q", buf.String(), rendered)
	}
}

func TestVoidElements(t *testing.T) {
	tests := []struct {
		tag      string
		expected string
	}{
		{"meta", `<meta charset="UTF-8">`},
		{"link", `<link href="/style.css" rel="stylesheet">`},
		{"img", `<img src="photo.jpg">`},
		{"br", `<br>`},
		{"hr", `<hr>`},
		{"input", `<input placeholder="text" type="text">`},
	}

	for _, tt := range tests {
		el := ui.NewElement(tt.tag)
		switch tt.tag {
		case "meta":
			el.SetAttribute("charset", "UTF-8")
		case "link":
			el.SetAttribute("rel", "stylesheet").SetAttribute("href", "/style.css")
		case "img":
			el.SetAttribute("src", "photo.jpg")
		case "input":
			el.SetAttribute("type", "text").SetAttribute("placeholder", "text")
		}

		result, err := el.Render()
		if err != nil {
			t.Fatalf("[%s] unexpected error: %v", tt.tag, err)
		}
		if result != tt.expected {
			t.Errorf("[%s] expected %q, got %q", tt.tag, tt.expected, result)
		}
	}
}

func TestNonVoidElementsStillClose(t *testing.T) {
	el := ui.NewElement("div")
	result, _ := el.Render()
	if result != "<div></div>" {
		t.Errorf("expected %q, got %q", "<div></div>", result)
	}

	el2 := ui.NewElement("script").SetAttribute("src", "/app.js")
	result2, _ := el2.Render()
	if result2 != `<script src="/app.js"></script>` {
		t.Errorf("expected script with closing tag, got %q", result2)
	}
}

func TestScriptInjection(t *testing.T) {
	el := ui.NewElement("div").
		SetContent("<script>alert('xss')</script>")

	result, err := el.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := "<div>&lt;script&gt;alert(&#39;xss&#39;)&lt;/script&gt;</div>"
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}
