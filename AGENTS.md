# Tests

- Keep tests simple, readable, and focused on the behavior being changed.
- Use the smallest setup and fewest assertions that clearly catch the regression.
- Keep unrelated behavior in separate tests.
- Use table-driven tests when all cases share the same setup and assertion flow. Use named fields so each case is easy to read.
- Keep conditional logic out of table-driven test loops. Split cases that need different setup or assertions into separate tests.
- Put success and error cases in separate tests. Avoid fields such as `expectErr` that switch between assertion paths.
- Add test helpers only when they hide repetitive plumbing and make the behavior under test easier to see.

# Releases

- When reviewing or preparing a PR that merges `alpha` into `main` for a stable release, flag to maintainers that it must use a regular merge commit (temporarily enabling merge commits in repository settings and disabling them again afterward) rather than a squash merge. See `RELEASING.md`.
