// Package tree_sitter_erlang provides the Tree-sitter grammar for Erlang.
package tree_sitter_erlang

// #cgo CFLAGS: -I${SRCDIR}/../../src -std=c11 -fPIC
// #cgo windows CFLAGS: -DTREE_SITTER_HIDE_SYMBOLS
// #include "../../src/parser.c"
// #include "../../src/scanner.c"
import "C"

import "unsafe"

// Language returns the compiled Erlang grammar as a TSLanguage pointer.
func Language() unsafe.Pointer {
	return unsafe.Pointer(C.tree_sitter_erlang())
}
