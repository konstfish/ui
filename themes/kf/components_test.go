package kf_test

import (
	"testing"

	ui "github.com/konstfish/ui/core"
	"github.com/konstfish/ui/themes/kf"
)

// render renders el and fails the test on error.
func render(t *testing.T, el *ui.Element) string {
	t.Helper()
	result, err := el.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	return result
}

func TestGroup(t *testing.T) {
	el := kf.Group(kf.Text("a"), kf.Text("b"))
	if got, want := render(t, el), "<div><span>a</span><span>b</span></div>"; got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestGroupEmpty(t *testing.T) {
	if got, want := render(t, kf.Group()), "<div></div>"; got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestGroupClass(t *testing.T) {
	el := kf.GroupClass("row", kf.Text("x"))
	if got, want := render(t, el), `<div class="row"><span>x</span></div>`; got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestPanel(t *testing.T) {
	el := kf.Panel(kf.Text("content"))
	if got, want := render(t, el), `<div class="panel"><span>content</span></div>`; got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestText(t *testing.T) {
	if got, want := render(t, kf.Text("hello")), "<span>hello</span>"; got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestTextEscapesContent(t *testing.T) {
	el := kf.Text("<script>alert('xss')</script>")
	want := "<span>&lt;script&gt;alert(&#39;xss&#39;)&lt;/script&gt;</span>"
	if got := render(t, el); got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestParagraph(t *testing.T) {
	if got, want := render(t, kf.Paragraph("body")), "<p>body</p>"; got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestHeaders(t *testing.T) {
	tests := []struct {
		el   *ui.Element
		want string
	}{
		{kf.Header1("one"), "<h1>one</h1>"},
		{kf.Header2("two"), "<h2>two</h2>"},
		{kf.Header3("three"), "<h3>three</h3>"},
	}
	for _, tt := range tests {
		if got := render(t, tt.el); got != tt.want {
			t.Errorf("expected %q, got %q", tt.want, got)
		}
	}
}

func TestLink(t *testing.T) {
	el := kf.Link("home", "/index.html")
	if got, want := render(t, el), `<a href="/index.html">home</a>`; got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestFieldset(t *testing.T) {
	el := kf.Fieldset("Details", kf.Text("inner"))
	want := `<fieldset class="panel panel-adjust"><legend>Details</legend><span>inner</span></fieldset>`
	if got := render(t, el); got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestForm(t *testing.T) {
	if got, want := render(t, kf.Form()), "<form></form>"; got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestTitleLogo(t *testing.T) {
	el := kf.TitleLogo("konstfish", "/logo.svg")
	// Children render before content in the template.
	want := `<div class="header-title"><img class="icon" src="/logo.svg">konstfish</div>`
	if got := render(t, el); got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestCode(t *testing.T) {
	el := kf.Code("go", "fmt.Println()")
	want := `<pre><code class="language-go">fmt.Println()</code></pre>`
	if got := render(t, el); got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestCodeEscapesContent(t *testing.T) {
	el := kf.Code("html", "<b>hi</b>")
	want := `<pre><code class="language-html">&lt;b&gt;hi&lt;/b&gt;</code></pre>`
	if got := render(t, el); got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestList(t *testing.T) {
	el := kf.List(kf.Text("a"), kf.Text("b"))
	want := "<ul><li><span>a</span></li><li><span>b</span></li></ul>"
	if got := render(t, el); got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestListEmpty(t *testing.T) {
	if got, want := render(t, kf.List()), "<ul></ul>"; got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}
