# Tests

- Prefer small, focused, compact tests. Each test should cover one behavior with the smallest setup and fewest assertions that clearly prove it.
- Prefer several short, clearly named tests over one large test that checks unrelated behaviors. Each test should be easy to read on its own.
- Use table-driven tests when all cases share the same setup and assertion flow. Use named fields so each case is easy to read.
- Keep conditional logic out of table-driven test loops. Split cases that need different setup or assertions into separate tests.
- Put success and error cases in separate tests. Avoid fields such as `expectErr` that switch between assertion paths.
- Separate positive and negative predicate cases into different tests. Use direct assertions such as `assert.True` and `assert.False`. Do not mix expected true and false results using fields such as `want bool`, `expected bool`, or `isEqual`, even when every case follows the same assertion flow.
- Add test helpers only when they hide repetitive plumbing and make the behavior under test easier to see.
