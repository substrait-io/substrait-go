# Releases

Core and `encoding/substraitproto` are versioned independently. Release Please
prepares a separate release PR for each module with releasable changes. The `main`
branch publishes stable releases; `alpha` publishes prereleases.

## Prepare and publish

1. Merge changes using [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/).
   Release Please uses the commit messages and changed file paths to propose a
   version for each affected module.
   Changes only under `encoding/substraitproto/` do not bump core.
2. Review the proposed versions and changelogs. For a major release, update the
   affected module path and imports before merging. Release Please does not make
   those Go source changes or validate module-path majors automatically.
3. Merge a module's release PR when it is ready. Release Please creates its tag
   and GitHub release. Core tags use `vX.Y.Z`; substraitproto tags use
   `encoding/substraitproto/vX.Y.Z`. Its first stable release is `v0.1.0`.

There is currently no CI or publication-time check that the proposed release
major matches the module path in `go.mod`. Verify this manually before merging a
release PR. For example, `v10.0.0` requires a module path ending in `/v10`, not
`/v9`. GitHub can publish a mismatched tag, but Go consumers will reject that
version. A fix is tracked in
[#133](https://github.com/substrait-io/substrait-go/issues/133).

Release PRs update the affected module changelogs and the channel's version
manifest. Publication does not modify files or create release-only commits.
Publishing multiple modules is not atomic; inspect the existing tags and
releases before retrying a failed workflow. Never delete or move published tags.

## Branch policy

Target non-breaking changes at `main`. Target breaking changes and changes that
need unreleased alpha APIs at `alpha`. Regularly merge `main` into `alpha` through
a PR so the next major includes fixes from the stable line.

The `Breaking change routing` check rejects PRs into `main` when the PR title
uses a Conventional Commit `!` marker or the body contains a `BREAKING CHANGE:`
or `BREAKING-CHANGE:` footer. Declare breaking changes in the PR title or body.
Both workflows parse the PR title and body with
[`conventional-commits-parser`](https://www.npmjs.com/package/conventional-commits-parser)
and the Conventional Commits preset. Mentioning a marker in ordinary prose does
not count as a declaration. The checks do not inspect individual commits.

Make `Breaking change routing` a required status check on `main` after this
workflow is merged there and has run. Also require `Go API compatibility (core)`
and `Go API compatibility (substraitproto)` on both `main` and `alpha`. Workflows
alone do not block merges. Commit-metadata rulesets do not enforce this policy
on the organization's current GitHub Free plan.

Squash merge individual feature and fix PRs into their target branch. Use
regular merge commits for `main` into `alpha` syncs and `alpha` into `main`
promotions. This preserves shared history between the long-lived branches.
The repository must allow merge commits, and neither branch should require
linear history.

For a reviewed promotion from this repository's `alpha` branch into `main`, a
repository admin manually bypasses the failing routing check. Confirm that the
usual reviews and all other required CI checks pass before using the bypass.
The existing admin bypass can also override other branch protections, so
maintainers must reserve this use for reviewed promotions.

## API compatibility

The Go API compatibility checks compare core and `encoding/substraitproto`
against the PR's target branch using Go's
[`apidiff`](https://pkg.go.dev/golang.org/x/exp/apidiff) tool. Each module is
loaded with its declared dependencies and `GOWORK=off`, as in CI. Changes to
module major-version paths are compared by package paths relative to each
module root.

An incompatible public API change requires a Conventional Commit `!` marker
in the PR title or a `BREAKING CHANGE:` or `BREAKING-CHANGE:` footer in the PR
body. The repository
uses the PR title and body as the default squash commit message. Preserve the
reviewed declaration when merging so Release Please recognizes the break.
A declared break can pass the API check on `alpha`; the routing check blocks
it on `main` until a reviewed promotion.

The checks cover the exported Go API visible to a Linux build. They do not
detect every source incompatibility, behavioral change, or wire-format break.
Review is still required, and maintainers must declare breaking changes that
the tool cannot detect.

## Alpha releases

Create `alpha` from `main` before starting the next breaking release. Develop
prereleases on `alpha`. Merging an alpha release PR creates an alpha tag
and marks its GitHub release as a prerelease. Core tags use
`vX.Y.Z-alpha.N`; substraitproto tags use
`encoding/substraitproto/vX.Y.Z-alpha.N`. Release Please tracks
these versions in `.release-please-manifest-alpha.json`, separately from stable
releases, and increments the alpha counter for subsequent releases in a series.

To start a new series, set `release-as` for each affected package in
`release-please-config-alpha.json`. The next series is configured to start at
`10.0.0-alpha.0` for core and `0.2.0-alpha.0` for substraitproto. Prepare the core
`/v10` module path and imports before publishing its first alpha. The codec keeps
its stable pre-1.0 policy of using minor versions for breaking changes.

Remove each package's `release-as` setting after its first alpha is tagged.
Until removed, the setting keeps selecting that exact version. Once removed,
Release Please uses the alpha manifest and increments the alpha counter.
Keep manifests as records of released versions; do not edit them to select the
next version. Review alpha release PRs to ensure their versions are newer than
existing tags.

Use the alpha config for these temporary overrides. The release workflow reads
it only on `alpha`. `Release-As` commit footers are not allowed. The existing PR
checks reject `Release-As:` lines in the PR title or body, regardless of case.
Those footers remain in history when `alpha` is merged into `main` and can force
the stable release proposal to use an alpha version.

When ready for a stable release, open a promotion PR from this repository's
`alpha` branch into `main`. Use a breaking Conventional Commit title, such as
`feat!: promote the next major release`, and describe the breaking changes in
the PR body. After review and all other required CI checks pass, a repository
admin bypasses the routing check and merges the PR with a regular merge commit.
Keep `alpha` for the next development cycle.

Keep the stable manifest unchanged; do not copy alpha versions into it. Review
the proposed versions for both modules after promotion. Publish stable core
first, then update substraitproto's dependency from alpha core to that stable
version before publishing stable substraitproto. Alpha tags remain prereleases
and are never moved or renamed.

## Updating substraitproto's core dependency

Update the requirement in `encoding/substraitproto/go.mod` in a normal PR when
substraitproto needs a newer core version. Publish that core version first. For
example, core can release `v9.1.0`, then a dependency update can ship as
`encoding/substraitproto/v0.1.1` if it does not break substraitproto's API. The two
version numbers do not need to match.

The same ordering applies to alphas. Publish a core alpha before updating
substraitproto to require it. Before publishing stable substraitproto, update its
requirement to a compatible published stable core version.

The repository's `go.work` uses core from the checkout for local development.
CI sets `GOWORK=off` to test each module against its declared dependencies. Check
that the declared core version contains the APIs substraitproto needs. See
[cross-module development](CONTRIBUTING.md#cross-module-development).
