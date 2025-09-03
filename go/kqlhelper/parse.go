package kqlhelper

import (
	"io"
	"strings"

	antlr "github.com/antlr4-go/antlr/v4"
	kqlgen "github.com/microsoft/Kusto-Query-Language/go/kqlparser"
)

// ParseQuery parses a Kusto query string and returns the parse tree root.
// Run generate.sh first to produce the Kql parser & lexer types in kqlparser.
func ParseQuery(input string) (antlr.Tree, error) {
	is := antlr.NewInputStream(input)
	lexer := kqlgen.NewKqlTokens(is)
	stream := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)
	p := kqlgen.NewKqlParser(stream)
	p.BuildParseTrees = true
	tree := p.Top()
	return tree, nil
}

// ParseQueryFromReader parses from an io.Reader.
func ParseQueryFromReader(r io.Reader) (antlr.Tree, error) {
	b, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	return ParseQuery(string(b))
}

// CollectTokens returns all default-channel token texts.
func CollectTokens(input string) ([]string, error) {
	is := antlr.NewInputStream(input)
	lexer := kqlgen.NewKqlTokens(is)
	var toks []string
	for {
		t := lexer.NextToken()
		if t == nil || t.GetTokenType() == antlr.TokenEOF {
			break
		}
		if t.GetChannel() == antlr.TokenDefaultChannel {
			toks = append(toks, t.GetText())
		}
	}
	return toks, nil
}

// SimpleTreeString produces a compact tree representation (debugging aid).
func SimpleTreeString(t antlr.Tree, ruleNames []string) string {
	var b strings.Builder
	var visit func(antlr.Tree, int)
	visit = func(n antlr.Tree, depth int) {
		for i := 0; i < depth; i++ {
			b.WriteByte(' ')
		}
		switch n := n.(type) {
		case antlr.RuleNode:
			rn := n.GetRuleContext()
			idx := rn.GetRuleIndex()
			name := "?"
			if idx >= 0 && idx < len(ruleNames) {
				name = ruleNames[idx]
			}
			b.WriteString(name)
			b.WriteByte('\n')
		case antlr.TerminalNode:
			b.WriteString("TOKEN:" + n.GetText())
			b.WriteByte('\n')
		default:
			b.WriteString("NODE")
			b.WriteByte('\n')
		}
		for i := 0; i < n.GetChildCount(); i++ {
			visit(n.GetChild(i), depth+1)
		}
	}
	visit(t, 0)
	return b.String()
}
