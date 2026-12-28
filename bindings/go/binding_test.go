package tree_sitter_cairo_test

import (
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_cairo "github.com/tree-sitter-grammars/tree-sitter-cairo/bindings/go"
)

func TestCanLoadGrammar(t *testing.T) {
	language := tree_sitter.NewLanguage(tree_sitter_cairo.Language())
	if language == nil {
		t.Errorf("Error loading Cairo grammar")
	}
}
