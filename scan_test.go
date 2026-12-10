package mdsource_test

import (
	"slices"
	"strings"
	"testing"

	"gitlab.com/khazlabz/mdsource"
)

func TestScan(t *testing.T) {
	for _, tc := range []struct {
		name   string
		input  string
		masked []int
		items  []int
		fences []mdsource.Fence
	}{
		{
			name:   "inline span and fence",
			input:  "Text with `~~~`\n\n~~~\n# example\n~~~\n",
			masked: []int{2, 3, 4},
			fences: []mdsource.Fence{{Opener: "~~~", StartLine: 2, EndLine: 4}},
		},
		{
			name:   "CRLF list fence and outdent",
			input:  "- ```mermaid\r\n  flowchart LR\r\n## Next\r\n",
			masked: []int{0, 1},
			items:  []int{0},
			fences: []mdsource.Fence{{Opener: "```mermaid", StartLine: 0, EndLine: 2}},
		},
		{
			name:   "CRLF fence at EOF",
			input:  "~~~\r\nexample\r\nlast",
			masked: []int{0, 1, 2},
			fences: []mdsource.Fence{{Opener: "~~~", StartLine: 0, EndLine: 3}},
		},
		{
			name:   "empty fence at EOF",
			input:  "~~~",
			masked: []int{0},
			fences: []mdsource.Fence{{Opener: "~~~", StartLine: 0, EndLine: 1}},
		},
		{
			name:   "quoted fenced examples and other literal blocks",
			input:  "> ~~~\n> - [x] quote\n> ~~~\n\n<!--\n~~~\n-->\n\n    ~~~\n",
			masked: []int{0, 1, 2, 4, 5, 6, 8},
		},
		{
			name:   "bare dash after reference definition",
			input:  "[ref]: /url\n-\n  ~~~\n- [x] example\n  ~~~\n\n- [ ] task\n",
			masked: []int{2, 3, 4},
			items:  []int{6},
			fences: []mdsource.Fence{{Opener: "~~~", StartLine: 2, EndLine: 4}},
		},
		{
			name:   "outer list continues after empty nested item",
			input:  "- +\n\n    ~~~\n  - [x] example\n    ~~~\n\n- [ ] task\n",
			masked: []int{2, 3, 4},
			items:  []int{0, 6},
			fences: []mdsource.Fence{{Opener: "~~~", StartLine: 2, EndLine: 4}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			doc := mdsource.Scan(tc.input)
			if got := strings.Join(doc.Lines, "\n"); got != tc.input {
				t.Fatalf("round trip = %q, want %q", got, tc.input)
			}
			if len(doc.Lines) != len(doc.Masked) || len(doc.Lines) != len(doc.ListItems) {
				t.Fatalf("annotation lengths do not match lines: %+v", doc)
			}
			if got := markedLines(doc.Masked); !slices.Equal(got, tc.masked) {
				t.Errorf("masked = %v, want %v", got, tc.masked)
			}
			if got := markedLines(doc.ListItems); !slices.Equal(got, tc.items) {
				t.Errorf("list items = %v, want %v", got, tc.items)
			}
			if !slices.Equal(doc.Fences, tc.fences) {
				t.Errorf("fences = %+v, want %+v", doc.Fences, tc.fences)
			}
		})
	}
}

func markedLines(annotations []bool) []int {
	var lines []int
	for line, marked := range annotations {
		if marked {
			lines = append(lines, line)
		}
	}
	return lines
}

func TestScanDocumentHeadings(t *testing.T) {
	input := "  ##\tReal ###\r\n\r\n" +
		"> ## Quoted\r\n\r\n- ## Listed\r\n\r\n" +
		"~~~\r\n## Fenced\r\n~~~\r\n\r\n    ## Indented\r\n\r\n" +
		"<!--\r\n## Commented\r\n-->\r\n\r\n" +
		"#not-atx\r\nSecond *line*\r\n-----\r\n\r\n#"
	want := []mdsource.Heading{
		{Level: 2, Text: "Real", StartLine: 0, EndLine: 1, ATX: true},
		{Level: 2, Text: "#not-atx\nSecond *line*", StartLine: 16, EndLine: 19},
		{Level: 1, StartLine: 20, EndLine: 21, ATX: true},
	}
	doc := mdsource.Scan(input)
	if !slices.Equal(doc.Headings, want) {
		t.Errorf("headings = %+v, want %+v", doc.Headings, want)
	}
}
