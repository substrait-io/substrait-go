# Releases

Core and `encoding/substraitproto` are versioned independently. Release Please
prepares a separate release PR for each module with releasable changes. The `main`
branch publishes stable releases; `alpha` publishes prereleases.

Target compatible changes at `main` and breaking changes at `alpha`. Declare
breaks with `!` in the PR title or a `BREAKING CHANGE:` footer in the PR body,
and preserve the declaration when squash merging. The API checks require these
markers for detected public Go API breaks; declare behavioral and wire-format
breaks manually. Regularly merge `main` into `alpha` with regular merge commits.

## Prepare and publish

1. Merge changes using [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/).
   Release Please uses the commit messages and changed file paths to propose a
   version for each affected module.
   Changes only under `encoding/substraitproto/` do not bump core.
2. Open the module's release PR and read the proposed version and changelog.
   Before publishing a new core major, merge its module-path and import updates
   into the target branch. Do this for alpha releases too. Release Please does
   not make those Go source changes or validate module-path majors automatically.
3. Close and reopen the bot-created release PR to trigger CI with the current
   `GITHUB_TOKEN` setup. Wait for review and CI to pass.
4. Merge the release PR, then open its `Release` workflow run and wait for it to
   finish. Confirm that the tag and GitHub release exist. Core tags use
   `vX.Y.Z`; substraitproto tags use `encoding/substraitproto/vX.Y.Z`.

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

## Alpha releases

Develop prereleases on `alpha`. Merging an alpha release PR creates an alpha tag
and marks its GitHub release as a prerelease. Core tags use
`vX.Y.Z-alpha.N`; substraitproto tags use
`encoding/substraitproto/vX.Y.Z-alpha.N`. Release Please tracks
these versions in `.release-please-manifest-alpha.json`, separately from stable
releases, and increments the alpha counter for subsequent releases in a series.

1. On `alpha`, set each affected package's `release-as` in
   `release-please-config-alpha.json` to its first version in the new series.
   The next series is core `10.0.0-alpha.0` and substraitproto `0.2.0-alpha.0`.
2. Merge changes into `alpha`, then follow the publishing steps above. Publish
   core before updating substraitproto to depend on it, as described below.
3. Remove each package's `release-as` setting after its first alpha is tagged.
   Until removed, it keeps selecting that exact version. Once removed, Release
   Please advances the alpha counter. Do not edit manifests to choose versions.

Do not use `Release-As` commit footers. PR checks reject them because they remain
in history after promotion and can override the stable release version.
Review alpha release PRs to ensure their versions are newer than existing tags.

When ready for a stable release, open an `alpha` → `main` promotion PR with a
breaking title such as `feat!: promote the next major release`. After review and
all other required CI checks pass, an admin bypasses `Breaking change routing`
and merges with a regular merge commit. Keep the stable manifest unchanged; do
not copy alpha versions into it. Merge the resulting stable release PRs in
core-first order. Alpha tags remain prereleases and are never moved or renamed.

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
