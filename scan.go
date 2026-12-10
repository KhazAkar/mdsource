// Package mdsource locates Markdown blocks in the original source.
package mdsource

import "strings"

// Document contains the source lines and block annotations.
type Document struct {
	// Lines are split on LF. Joining them with LF reconstructs the input.
	Lines []string
	// Masked marks lines that belong to literal blocks or their delimiters.
	Masked []bool
	// ListItems marks lines on which Markdown list items begin.
	ListItems []bool
	// Fences reports fenced blocks outside block quotes in source order.
	Fences []Fence
	// Headings reports document-level headings in source order.
	Headings []Heading
}

// Heading locates a Markdown heading outside lists and block quotes.
type Heading struct {
	Level int
	// Text is the original Markdown heading text without delimiters.
	// Multiple Setext text lines are joined with LF.
	Text string
	// StartLine and EndLine form a zero-based half-open range.
	// The range includes the Setext underline, if one is present.
	StartLine int
	EndLine   int
	// ATX distinguishes hash headings from underlined Setext headings.
	ATX bool
}

// Fence locates a fenced block within Document.Lines.
type Fence struct {
	// Opener contains the delimiter and info string with trailing space removed.
	Opener string
	// StartLine is the zero-based opener line.
	StartLine int
	// EndLine is the exclusive end of the body, before the closer if present.
	EndLine int
}

// Scan finds block boundaries while retaining the original source lines.
func Scan(source string) Document {
	lines := strings.Split(source, "\n")
	doc := Document{
		Lines:     lines,
		Masked:    make([]bool, len(lines)),
		ListItems: make([]bool, len(lines)),
	}
	scanBlocks([]byte(strings.ReplaceAll(source, "\r\n", "\n")), &doc)
	return doc
}
