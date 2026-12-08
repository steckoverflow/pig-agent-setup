package web

import (
	"io"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// skipped elements carry no readable text, or only navigation chrome.
var skipped = map[atom.Atom]bool{
	atom.Script: true, atom.Style: true, atom.Noscript: true, atom.Template: true,
	atom.Svg: true, atom.Math: true, atom.Canvas: true, atom.Iframe: true, atom.Object: true,
	atom.Head: true, atom.Nav: true, atom.Footer: true, atom.Form: true, atom.Button: true,
	atom.Select: true, atom.Textarea: true, atom.Input: true,
}

// block elements start a new line.
var block = map[atom.Atom]bool{
	atom.Address: true, atom.Article: true, atom.Aside: true, atom.Blockquote: true,
	atom.Br: true, atom.Dd: true, atom.Details: true, atom.Div: true, atom.Dl: true,
	atom.Dt: true, atom.Figcaption: true, atom.Figure: true, atom.H1: true, atom.H2: true,
	atom.H3: true, atom.H4: true, atom.H5: true, atom.H6: true, atom.Header: true,
	atom.Hr: true, atom.Li: true, atom.Main: true, atom.Ol: true, atom.P: true,
	atom.Pre: true, atom.Section: true, atom.Summary: true, atom.Table: true,
	atom.Tr: true, atom.Ul: true, atom.Caption: true,
}

// htmlToText parses HTML and returns its title and readable text.
func htmlToText(r io.Reader) (title, text string, err error) {
	doc, err := html.Parse(r)
	if err != nil {
		return "", "", err
	}
	t := &textWriter{}
	var walk func(n *html.Node, pre bool)
	walk = func(n *html.Node, pre bool) {
		switch n.Type {
		case html.TextNode:
			t.text(n.Data, pre)
			return
		case html.ElementNode:
			if skipped[n.DataAtom] {
				return
			}
			if hidden(n) {
				return
			}
			isBlock := block[n.DataAtom]
			if isBlock {
				t.newline()
			}
			switch n.DataAtom {
			case atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6:
				t.blankLine()
				t.write(strings.Repeat("#", int(n.Data[1]-'0')) + " ")
			case atom.Li:
				t.write("- ")
			case atom.Td, atom.Th:
				t.write(" | ")
			case atom.Img:
				if alt := attr(n, "alt"); strings.TrimSpace(alt) != "" {
					t.text("[image: "+alt+"]", false)
				}
			}
			pre = pre || n.DataAtom == atom.Pre
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				walk(c, pre)
			}
			if isBlock {
				t.newline()
			}
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c, pre)
		}
	}
	walk(doc, false)
	if tn := find(doc, atom.Title); tn != nil {
		title = strings.Join(strings.Fields(nodeText(tn)), " ")
	}
	return title, t.String(), nil
}

func hidden(n *html.Node) bool {
	for _, a := range n.Attr {
		switch a.Key {
		case "hidden":
			return true
		case "aria-hidden":
			if a.Val == "true" {
				return true
			}
		}
	}
	return false
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func find(n *html.Node, a atom.Atom) *html.Node {
	if n.Type == html.ElementNode && n.DataAtom == a {
		return n
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if f := find(c, a); f != nil {
			return f
		}
	}
	return nil
}

func nodeText(n *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return b.String()
}

// textWriter collapses whitespace and keeps at most one blank line in a row.
type textWriter struct {
	b         strings.Builder
	lineStart bool // at the start of a line (or of the text)
	newlines  int  // newlines written at the end of the text
	space     bool // a space is pending before the next word
}

func (t *textWriter) write(s string) {
	if t.b.Len() > 0 && t.space && !t.lineStart {
		t.b.WriteByte(' ')
	}
	t.space = false
	t.b.WriteString(s)
	t.lineStart = false
	t.newlines = 0
}

func (t *textWriter) text(s string, pre bool) {
	if pre {
		for i, line := range strings.Split(s, "\n") {
			if i > 0 {
				t.b.WriteByte('\n')
				t.lineStart = true
			}
			if line != "" {
				t.write(line)
			}
		}
		return
	}
	if s == "" {
		return
	}
	leading := isSpace(s[0])
	trailing := isSpace(s[len(s)-1])
	words := strings.Fields(s)
	if len(words) == 0 {
		t.space = t.space || leading
		return
	}
	if leading {
		t.space = true
	}
	for i, w := range words {
		if i > 0 {
			t.space = true
		}
		t.write(w)
	}
	t.space = trailing
}

// newline ends the current line, if it has text.
func (t *textWriter) newline() {
	t.space = false
	if t.b.Len() == 0 || t.newlines > 0 {
		t.lineStart = true
		return
	}
	t.b.WriteByte('\n')
	t.newlines = 1
	t.lineStart = true
}

// blankLine puts one empty line before the next text, as before a heading.
func (t *textWriter) blankLine() {
	t.newline()
	if t.b.Len() > 0 && t.newlines == 1 {
		t.b.WriteByte('\n')
		t.newlines = 2
	}
}

func (t *textWriter) String() string {
	lines := strings.Split(t.b.String(), "\n")
	out := make([]string, 0, len(lines))
	blank := 0
	for _, l := range lines {
		l = strings.TrimRight(l, " \t")
		if strings.TrimSpace(l) == "" {
			blank++
			if blank > 1 {
				continue
			}
			l = ""
		} else {
			blank = 0
		}
		out = append(out, l)
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

func isSpace(c byte) bool {
	return c == ' ' || c == '\n' || c == '\t' || c == '\r' || c == '\f'
}
