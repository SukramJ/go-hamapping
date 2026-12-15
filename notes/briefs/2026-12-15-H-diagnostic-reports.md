# Brief H — diagnostic report sections (go-fabric concept v14, wave H)

Source: the coordinator's brief of 2026-12-15 (go-fabric
`docs/concept-v14-pairing-report.md` §H, §I.3, §I.6).

- Bump go-fabric to v0.41.0 (Go toolchain: 1.27.5 is current).
- A section source the host registers through
  `node.Node.AddDiagnosticSection`: per entity the mapping decision (HA
  entity → device type, clusters, options applied) and why the mapping
  refused a command — structured, free of secrets; entity ids and names in
  attributes go-fabric hashes in the public variant (`diagreport` redact
  allow-list). Decide which kinds fit and record why.
- Tests, changelog. No tag: a release needs the owner.
- Consumer: go-ha2fabric registers the sources on every node (its own PR).
