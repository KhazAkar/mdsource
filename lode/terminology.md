# terminology

- Mask: one Boolean per source line. A true entry marks literal
  content or a delimiter that should be skipped when reading document
  structure.
- Fence range: a zero-based opener line and an exclusive body end.
  The end can be a closing delimiter, a list outdent, or EOF.
- Heading range: a zero-based, half-open range that includes the
  Setext underline. Document-level headings exclude list and quote
  headings. ATX headings start with hash delimiters.
