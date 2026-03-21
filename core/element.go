package ui

import (
	"bytes"
	"html"
	"io"
	"text/template"
)

type Element struct {
	Tag        string
	Classes    []string
	Id         string
	Attributes map[string]string
	Content    interface{}
	Children   []*Element
}

func NewElement(tag string) *Element {
	return &Element{
		Tag:        tag,
		Classes:    make([]string, 0),
		Attributes: make(map[string]string),
		Children:   make([]*Element, 0),
	}
}

func (e *Element) AddClass(class string) *Element {
	e.Classes = append(e.Classes, class)
	return e
}

func (e *Element) AddClasses(class ...string) *Element {
	for _, c := range class {
		e.Classes = append(e.Classes, c)
	}

	return e
}

func (e *Element) SetId(id string) *Element {
	e.Id = id
	return e
}

func (e *Element) SetAttribute(key string, value string) *Element {
	e.Attributes[key] = value
	return e
}

func (e *Element) SetContent(content string) *Element {
	e.Content = html.EscapeString(content)
	return e
}

func (e *Element) AddChild(child *Element) *Element {
	e.Children = append(e.Children, child)
	return e
}

// voidElements is the set of HTML elements that must not have a closing tag.
// https://html.spec.whatwg.org/multipage/syntax.html#void-elements
var voidElements = map[string]bool{
	"area":   true,
	"base":   true,
	"br":     true,
	"col":    true,
	"embed":  true,
	"hr":     true,
	"img":    true,
	"input":  true,
	"link":   true,
	"meta":   true,
	"source": true,
	"track":  true,
	"wbr":    true,
}

// IsVoid returns true if this element is a void element (no closing tag).
func (e *Element) IsVoid() bool {
	return voidElements[e.Tag]
}

var TemplateElement = template.Must(template.New("element").Parse(
	`{{define "element"}}<{{.Tag}}{{if .Classes}} class="{{range $i, $class := .Classes}}{{if $i}} {{end}}{{$class}}{{end}}"{{end}}{{if .Id}} id="{{.Id}}"{{end}}{{range $key, $value := .Attributes}} {{$key}}="{{$value}}"{{end}}{{if .IsVoid}}>{{else}}>{{range .Children}}{{template "element" .}}{{end}}{{if .Content}}{{.Content}}{{end}}</{{.Tag}}>{{end}}{{end}}`,
))

// WriteTo writes the rendered HTML to w, implementing io.WriterTo.
func (e *Element) WriteTo(w io.Writer) (int64, error) {
	cw := &countWriter{w: w}
	err := TemplateElement.ExecuteTemplate(cw, "element", e)
	return cw.n, err
}

func (e *Element) Render() (string, error) {
	var buf bytes.Buffer
	_, err := e.WriteTo(&buf)
	if err != nil {
		return "", err
	}
	return buf.String(), nil
}
