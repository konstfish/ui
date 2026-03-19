package ui_test

import (
	"strings"
	"testing"

	ui "github.com/konstfish/ui/core"
)

// TestMultipleClasses tests adding multiple classes to an element
func TestMultipleClasses(t *testing.T) {
	el := ui.NewElement("div").
		AddClass("class1").
		AddClass("class2").
		AddClass("class3")

	result, err := el.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := `<div class="class1 class2 class3"></div>`
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

// TestAddClassesVariadic tests adding multiple classes using AddClasses
func TestAddClassesVariadic(t *testing.T) {
	el := ui.NewElement("div").
		AddClasses("class1", "class2", "class3")

	result, err := el.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := `<div class="class1 class2 class3"></div>`
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

// TestMultipleAttributes tests adding multiple attributes to an element
func TestMultipleAttributes(t *testing.T) {
	el := ui.NewElement("input").
		SetAttribute("type", "text").
		SetAttribute("placeholder", "Enter text").
		SetAttribute("required", "required")

	result, err := el.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Check that all attributes are present
	if !strings.Contains(result, `type="text"`) {
		t.Errorf("missing type attribute in result: %s", result)
	}
	if !strings.Contains(result, `placeholder="Enter text"`) {
		t.Errorf("missing placeholder attribute in result: %s", result)
	}
	if !strings.Contains(result, `required="required"`) {
		t.Errorf("missing required attribute in result: %s", result)
	}
}

// TestAttributeOverwrite tests that setting an attribute twice overwrites the first value
func TestAttributeOverwrite(t *testing.T) {
	el := ui.NewElement("div").
		SetAttribute("data-value", "first").
		SetAttribute("data-value", "second")

	result, err := el.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result, `data-value="second"`) {
		t.Errorf("expected data-value to be 'second', got: %s", result)
	}
	if strings.Contains(result, `data-value="first"`) {
		t.Errorf("expected first value to be overwritten, got: %s", result)
	}
}

// TestEmptyElement tests rendering an element with no attributes or content
func TestEmptyElement(t *testing.T) {
	el := ui.NewElement("div")

	result, err := el.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := "<div></div>"
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

// TestDeeplyNestedElements tests rendering deeply nested elements
func TestDeeplyNestedElements(t *testing.T) {
	el := ui.NewElement("div").
		AddChild(
			ui.NewElement("ul").
				AddChild(
					ui.NewElement("li").
						SetContent("Item 1"),
				).
				AddChild(
					ui.NewElement("li").
						SetContent("Item 2"),
				),
		)

	result, err := el.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := "<div><ul><li>Item 1</li><li>Item 2</li></ul></div>"
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

// TestComplexNesting tests a more complex nested structure
func TestComplexNesting(t *testing.T) {
	el := ui.NewElement("article").
		AddClass("post").
		AddChild(
			ui.NewElement("header").
				AddChild(
					ui.NewElement("h1").
						SetContent("Title"),
				),
		).
		AddChild(
			ui.NewElement("section").
				AddClass("content").
				AddChild(
					ui.NewElement("p").
						SetContent("Paragraph 1"),
				).
				AddChild(
					ui.NewElement("p").
						SetContent("Paragraph 2"),
				),
		)

	result, err := el.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expectedParts := []string{
		`<article class="post">`,
		`<header>`,
		`<h1>Title</h1>`,
		`<section class="content">`,
		`<p>Paragraph 1</p>`,
		`<p>Paragraph 2</p>`,
	}

	for _, part := range expectedParts {
		if !strings.Contains(result, part) {
			t.Errorf("expected result to contain %q, got: %s", part, result)
		}
	}
}

// TestHTMLEscaping tests that HTML special characters are properly escaped
func TestHTMLEscaping(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		expected string
	}{
		{
			name:     "less than and greater than",
			content:  "<div>",
			expected: "&lt;div&gt;",
		},
		{
			name:     "ampersand",
			content:  "Tom & Jerry",
			expected: "Tom &amp; Jerry",
		},
		{
			name:     "quotes",
			content:  `He said "hello"`,
			expected: "He said &#34;hello&#34;",
		},
		{
			name:     "single quotes",
			content:  "It's mine",
			expected: "It&#39;s mine",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			el := ui.NewElement("div").SetContent(tt.content)
			result, err := el.Render()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !strings.Contains(result, tt.expected) {
				t.Errorf("expected result to contain %q, got: %s", tt.expected, result)
			}
		})
	}
}

// TestSelfClosingTagsWithContent tests that self-closing tags render correctly
func TestSelfClosingTagsWithContent(t *testing.T) {
	// Even though <img> is typically self-closing, the Element implementation
	// uses the same template for all tags
	el := ui.NewElement("img").
		SetAttribute("src", "/image.png").
		SetAttribute("alt", "An image")

	result, err := el.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result, `<img`) {
		t.Errorf("expected img tag, got: %s", result)
	}
	if !strings.Contains(result, `src="/image.png"`) {
		t.Errorf("expected src attribute, got: %s", result)
	}
	if !strings.Contains(result, `alt="An image"`) {
		t.Errorf("expected alt attribute, got: %s", result)
	}
}

// TestChainedMethodCalls tests that all methods return *Element for chaining
func TestChainedMethodCalls(t *testing.T) {
	el := ui.NewElement("button").
		SetId("submit-btn").
		AddClass("btn").
		AddClass("btn-primary").
		SetAttribute("type", "submit").
		SetAttribute("disabled", "disabled").
		SetContent("Submit")

	result, err := el.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expectedParts := []string{
		`id="submit-btn"`,
		`class="btn btn-primary"`,
		`type="submit"`,
		`disabled="disabled"`,
		`>Submit<`,
	}

	for _, part := range expectedParts {
		if !strings.Contains(result, part) {
			t.Errorf("expected result to contain %q, got: %s", part, result)
		}
	}
}

// TestEmptyClassList tests rendering with no classes
func TestEmptyClassList(t *testing.T) {
	el := ui.NewElement("div").SetId("test")

	result, err := el.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should not contain class attribute
	if strings.Contains(result, "class=") {
		t.Errorf("expected no class attribute, got: %s", result)
	}

	expected := `<div id="test"></div>`
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

// TestContentAndChildren tests that both content and children can coexist
func TestContentAndChildren(t *testing.T) {
	el := ui.NewElement("div").
		SetContent("Text content").
		AddChild(ui.NewElement("span").SetContent("Child"))

	result, err := el.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Both should be present - children first, then content
	expected := "<div><span>Child</span>Text content</div>"
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

// TestSpecialAttributeValues tests attributes with special characters
func TestSpecialAttributeValues(t *testing.T) {
	el := ui.NewElement("div").
		SetAttribute("data-json", `{"key": "value"}`)

	result, err := el.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Attributes are not escaped by html/template by default in attribute position
	if !strings.Contains(result, `data-json=`) {
		t.Errorf("expected data-json attribute, got: %s", result)
	}
}

// TestPageStyleSheetHelper tests the AddStyleSheet helper method
func TestPageStyleSheetHelper(t *testing.T) {
	page := ui.NewPage().AddStyleSheet("/custom.css")

	result, err := page.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result, `href="/custom.css"`) {
		t.Errorf("expected stylesheet href, got: %s", result)
	}
	if !strings.Contains(result, `rel="stylesheet"`) {
		t.Errorf("expected rel=stylesheet, got: %s", result)
	}
}

// TestPageMultipleScripts tests adding multiple scripts
func TestPageMultipleScripts(t *testing.T) {
	page := ui.NewPage().
		AddScript("/jquery.js").
		AddScript("/bootstrap.js").
		AddScript("/app.js")

	result, err := page.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	scripts := []string{"/jquery.js", "/bootstrap.js", "/app.js"}
	for _, script := range scripts {
		if !strings.Contains(result, script) {
			t.Errorf("expected script %q in result", script)
		}
	}
}

// TestPageBodyWithChildren tests adding children to page body
func TestPageBodyWithChildren(t *testing.T) {
	page := ui.NewPage()
	page.Body.AddChild(
		ui.NewElement("h1").SetContent("Hello"),
	).AddChild(
		ui.NewElement("p").SetContent("World"),
	)

	result, err := page.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result, "<h1>Hello</h1>") {
		t.Errorf("expected h1 tag in result")
	}
	if !strings.Contains(result, "<p>World</p>") {
		t.Errorf("expected p tag in result")
	}
}

// TestPageDoctype tests that DOCTYPE is present
func TestPageDoctype(t *testing.T) {
	page := ui.NewPage()

	result, err := page.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.HasPrefix(strings.TrimSpace(result), "<!DOCTYPE html>") {
		t.Errorf("expected DOCTYPE html at beginning, got: %s", result[:50])
	}
}

// TestPageLanguage tests that the language attribute is set
func TestPageLanguage(t *testing.T) {
	page := ui.NewPage()

	result, err := page.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result, `lang="en"`) {
		t.Errorf("expected lang attribute, got: %s", result)
	}
}

// TestPageDefaultMeta tests that default meta tags are present
func TestPageDefaultMeta(t *testing.T) {
	page := ui.NewPage()

	result, err := page.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result, `charset="UTF-8"`) {
		t.Errorf("expected charset meta tag, got: %s", result)
	}
	if !strings.Contains(result, `viewport`) {
		t.Errorf("expected viewport meta tag, got: %s", result)
	}
}

// TestCompletePageConstruction tests building a complete page
func TestCompletePageConstruction(t *testing.T) {
	page := ui.NewPage().
		SetTitle("Test Site").
		SetDescription("A test website").
		AddMeta("author", "Test Author").
		AddStyleSheet("/style.css").
		AddScript("/script.js")

	page.Body.AddChild(
		ui.NewElement("header").
			AddClass("site-header").
			AddChild(
				ui.NewElement("h1").SetContent("Welcome"),
			),
	).AddChild(
		ui.NewElement("main").
			AddChild(
				ui.NewElement("p").SetContent("Content here"),
			),
	)

	result, err := page.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expectedParts := []string{
		"<!DOCTYPE html>",
		`lang="en"`,
		"<title>Test Site</title>",
		`name="description"`,
		`content="A test website"`,
		`name="author"`,
		`content="Test Author"`,
		`href="/style.css"`,
		`src="/script.js"`,
		`class="site-header"`,
		"<h1>Welcome</h1>",
		"<p>Content here</p>",
	}

	for _, part := range expectedParts {
		if !strings.Contains(result, part) {
			t.Errorf("expected result to contain %q", part)
		}
	}
}

// TestElementWithOnlyId tests an element with only an ID set
func TestElementWithOnlyId(t *testing.T) {
	el := ui.NewElement("div").SetId("unique-id")

	result, err := el.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := `<div id="unique-id"></div>`
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

// TestMultipleChildrenAddition tests adding multiple children separately
func TestMultipleChildrenAddition(t *testing.T) {
	parent := ui.NewElement("ul")

	for i := 1; i <= 3; i++ {
		parent.AddChild(
			ui.NewElement("li").SetContent("Item"),
		)
	}

	result, err := parent.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := "<ul><li>Item</li><li>Item</li><li>Item</li></ul>"
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

// TestEmptyAttributeValue tests setting an attribute with empty value
func TestEmptyAttributeValue(t *testing.T) {
	el := ui.NewElement("input").
		SetAttribute("data-test", "")

	result, err := el.Render()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result, `data-test=""`) {
		t.Errorf("expected empty attribute value, got: %s", result)
	}
}
