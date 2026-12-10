# Quirks and gotchas

- Goldmark v1.8.7 and v2.1.17 handle two fence boundaries differently
  from CommonMark.js 0.31.2. The pinned fork and verification
  details are recorded in [ADR-2026-12-09-001](../adr/ADR-2026-12-09-001.md).
- A GitLab generic source archive is not a Go proxy. The review proxy
  serves versioned metadata, manifests, and module ZIPs; private
  resolution does not mean GitLab can resolve the pinned commits.
