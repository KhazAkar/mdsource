# mdsource

mdsource locates Markdown blocks for tools that edit or inspect the original
text. `Scan` returns the original lines, a mask for literal blocks, the lines
where list items begin, fence body ranges, and document-level headings with
their source ranges. All indexes are zero-based.

```go
doc := mdsource.Scan("~~~\nexample\n~~~\n")
for _, fence := range doc.Fences {
	body := doc.Lines[fence.StartLine+1 : fence.EndLine]
	// Use the original body lines, including any indentation.
	_ = body
}
```

The only dependency is a pinned Goldmark v1.8.7 fork with two upstream-ready
boundary fixes in [patches](patches/). There is no Go workspace or replace
directive. Review builds use versioned module archives on a private Go
proxy; the candidate revisions are not available from GitLab.

See the [verification steps](lode/practices.md) and the
[design decision](lode/adr/ADR-2026-12-09-001.md).

## License

The mdsource wrapper is licensed under the GNU General Public License,
version 3 or (at your option) any later version (GPL-3.0-or-later).
See [LICENSE](LICENSE).

Goldmark is MIT-licensed. Its upstream [copyright and MIT permission
notice](patches/LICENSE.goldmark) is included alongside the Goldmark
patch copies.
