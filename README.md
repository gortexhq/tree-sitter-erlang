# tree-sitter-erlang

[WhatsApp/tree-sitter-erlang](https://github.com/WhatsApp/tree-sitter-erlang)
(Apache-2.0, see `LICENSE`), packaged for Go and used by
[Gortex](https://github.com/zzet/gortex).

Upstream release: 0.23.0 (commit `050f27b277519c217b370b25e1977f1fa5da3027`, 2026-12-07).

## What is from upstream

`LICENSE`, and these files copied unchanged: `src/`: `parser.c`, `scanner.c`, `tree_sitter/*.h`.

## What is ours

`go.mod`, `bindings/go/` and this file.

## Refresh

```sh
git clone https://github.com/WhatsApp/tree-sitter-erlang upstream
git -C upstream checkout <release tag>
cp upstream/src/parser.c upstream/src/scanner.c src/
cp upstream/src/tree_sitter/*.h src/tree_sitter/
cp upstream/LICENSE .
```

Read the scanner changes, put the new release and commit in this file, and
test with Gortex through a local `replace` before tagging.
