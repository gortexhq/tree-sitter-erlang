package tree_sitter_erlang

import "testing"

func TestLanguage(t *testing.T) {
	if Language() == nil {
		t.Fatal("missing Erlang grammar")
	}
}
