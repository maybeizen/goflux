---
trigger: always_on
---
# Testing and quality
- 100% unit statement coverage in every shipped production SDK package and in aggregate; do not round, filter, exclude, add dummy tests or weaken assertions. Generated production code counts. Test every documented branch/error path independently of the percentage.
- Test with fake time, offline HTTP/WebSocket fixtures and injected failures; no real tokens, live calls, time.Sleep synchronization or arbitrary timing in default unit tests.
- Run formatter, vet, build, module verification, unit coverage gate, race tests, pinned lint/vulnerability checks, relevant fuzz smoke tests and contract checks. Do not claim success if skipped, blocked or unrun. No merging a failing feature into dev.
- Tests, examples and docs belong to the same feature commit; all exported identifiers have GoDoc. No placeholders or unimplemented stubs presented as supported functionality.
