package mdsource

import (
	"reflect"
	"sort"
	"strings"

	"gitlab.com/khazlabz/goldmark/ast"
	"gitlab.com/khazlabz/goldmark/parser"
	"gitlab.com/khazlabz/goldmark/text"
)

var (
	fencePositionsKey = parser.NewContextKey()
	listItemLinesKey  = parser.NewContextKey()
	atxHeadingsKey    = parser.NewContextKey()
	sourceParser      = newSourceParser()
)

type fencePosition struct {
	fence     Fence
	maskedEnd int
}

type fencePositions map[ast.Node]fencePosition

// Goldmark's fence AST records body segments, so capture delimiter
// positions while the reader is still on those lines.
type positionFenceParser struct{ parser.BlockParser }

func (p positionFenceParser) Open(parent ast.Node, reader text.Reader, context parser.Context) (ast.Node, parser.State) {
	line, _ := reader.PeekLine()
	lineNumber, _ := reader.Position()
	offset := context.BlockOffset()
	node, state := p.BlockParser.Open(parent, reader, context)
	if node != nil {
		positions := context.Get(fencePositionsKey).(fencePositions)
		positions[node] = fencePosition{
			fence: Fence{
				Opener:    strings.TrimRight(string(line[offset:]), " \t\r\n"),
				StartLine: lineNumber,
				EndLine:   lineNumber + 1,
			},
			maskedEnd: lineNumber + 1,
		}
	}
	return node, state
}

func (p positionFenceParser) Continue(node ast.Node, reader text.Reader, context parser.Context) parser.State {
	lineNumber, _ := reader.Position()
	state := p.BlockParser.Continue(node, reader, context)
	positions := context.Get(fencePositionsKey).(fencePositions)
	position := positions[node]
	position.maskedEnd = lineNumber + 1
	position.fence.EndLine = lineNumber
	if state&parser.Close == 0 {
		position.fence.EndLine++
	}
	positions[node] = position
	return state
}

type positionListItemParser struct{ parser.BlockParser }

func (p positionListItemParser) Open(parent ast.Node, reader text.Reader, context parser.Context) (ast.Node, parser.State) {
	line, _ := reader.Position()
	node, state := p.BlockParser.Open(parent, reader, context)
	if node != nil {
		context.Get(listItemLinesKey).([]bool)[line] = true
	}
	return node, state
}

type atxHeadingParser struct{ parser.BlockParser }

func (p atxHeadingParser) Open(parent ast.Node, reader text.Reader, context parser.Context) (ast.Node, parser.State) {
	node, state := p.BlockParser.Open(parent, reader, context)
	if node != nil && parent.Kind() == ast.KindDocument {
		context.Get(atxHeadingsKey).(map[ast.Node]bool)[node] = true
	}
	return node, state
}

func newSourceParser() parser.Parser {
	blocks := parser.DefaultBlockParsers()
	fenceType := reflect.TypeOf(parser.NewFencedCodeBlockParser())
	listItemType := reflect.TypeOf(parser.NewListItemParser())
	atxType := reflect.TypeOf(parser.NewATXHeadingParser())
	for i, block := range blocks {
		switch reflect.TypeOf(block.Value) {
		case fenceType:
			blocks[i].Value = positionFenceParser{block.Value.(parser.BlockParser)}
		case listItemType:
			blocks[i].Value = positionListItemParser{block.Value.(parser.BlockParser)}
		case atxType:
			blocks[i].Value = atxHeadingParser{block.Value.(parser.BlockParser)}
		}
	}
	return parser.NewParser(
		parser.WithBlockParsers(blocks...),
		parser.WithInlineParsers(parser.DefaultInlineParsers()...),
		parser.WithParagraphTransformers(parser.DefaultParagraphTransformers()...),
	)
}

func scanBlocks(input []byte, doc *Document) {
	lineStarts := make([]int, 1, len(doc.Lines))
	for i, b := range input {
		if b == '\n' {
			lineStarts = append(lineStarts, i+1)
		}
	}
	lineAt := func(offset int) int {
		return sort.Search(len(lineStarts), func(i int) bool { return lineStarts[i] > offset }) - 1
	}

	positions := make(fencePositions)
	atxHeadings := make(map[ast.Node]bool)
	context := parser.NewContext()
	context.Set(fencePositionsKey, positions)
	context.Set(listItemLinesKey, doc.ListItems)
	context.Set(atxHeadingsKey, atxHeadings)
	root := sourceParser.Parse(text.NewReader(input), parser.WithContext(context))

	quoteDepth := 0
	// The visitor never returns an error.
	_ = ast.Walk(root, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if _, isQuote := node.(*ast.Blockquote); isQuote {
			if entering {
				quoteDepth++
			} else {
				quoteDepth--
			}
		}
		if !entering {
			return ast.WalkContinue, nil
		}

		switch block := node.(type) {
		case *ast.FencedCodeBlock:
			position := positions[block]
			for i := position.fence.StartLine; i < position.maskedEnd; i++ {
				doc.Masked[i] = true
			}
			if quoteDepth == 0 {
				doc.Fences = append(doc.Fences, position.fence)
			}
		case *ast.CodeBlock:
			markSegments(block.Lines(), doc.Masked, lineAt)
		case *ast.Heading:
			if block.Parent() == root {
				doc.Headings = append(doc.Headings, readHeading(block, input, lineAt, atxHeadings[block]))
			}
		case *ast.HTMLBlock:
			markSegments(block.Lines(), doc.Masked, lineAt)
			if block.HasClosure() {
				doc.Masked[lineAt(block.ClosureLine.Start)] = true
			}
		}
		return ast.WalkContinue, nil
	})
}

func readHeading(block *ast.Heading, input []byte, lineAt func(int) int, atx bool) Heading {
	start := lineAt(block.Pos())
	end := start + 1
	lines := block.Lines()
	content := make([]string, lines.Len())
	for i := range content {
		segment := lines.At(i)
		content[i] = strings.Trim(string(segment.Value(input)), " \t\n")
	}
	if !atx && lines.Len() > 0 {
		end = lineAt(lines.At(lines.Len()-1).Start) + 2
	}
	return Heading{Level: block.Level, Text: strings.Join(content, "\n"), StartLine: start, EndLine: end, ATX: atx}
}

func markSegments(segments *text.Segments, masked []bool, lineAt func(int) int) {
	for i := 0; i < segments.Len(); i++ {
		masked[lineAt(segments.At(i).Start)] = true
	}
}
