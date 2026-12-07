# Releases

Core and `encoding/substraitproto` are versioned independently. Release Please
prepares a separate release PR for each module with releasable changes. The `main`
branch publishes stable releases; `alpha` publishes prereleases.

The Go API compatibility checks compare both modules against the PR's target
branch. Declare detected breaks with `!` in a Conventional Commit PR title,
such as `feat(types)!: remove legacy types`. Optionally add details in a
`BREAKING CHANGE:` / `BREAKING-CHANGE:` footer in the PR body. A body footer alone
does not satisfy the check. Preserve the title marker when squash merging so
Release Please recognizes the break.
Behavioral and wire-format breaks still need manual review and declaration.

Target `alpha` for breaking changes. The `Breaking change routing` check rejects
PRs targeting `main` when their title or body declares a break. Make this a
required check on `main` to enforce the policy. Maintainers may bypass it for a
reviewed promotion from this repository's `alpha` branch to `main`.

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

## Alpha releases

Pushes to `main` trigger the `Sync Main to Alpha` workflow, which maintains a
rolling `sync/main-to-alpha` branch based on `alpha` with `main` merged in and
opens a PR targeting `alpha`. Close and reopen the PR (or click **Update
branch**) to trigger required CI checks, then merge it using a regular merge
commit to preserve git ancestry between `main` and `alpha`. Regular feature PRs
targeting `alpha` continue to use squash merges. If a conflict-free sync includes workflow file changes that `GITHUB_TOKEN`
cannot push, run `.github/scripts/sync-alpha.sh` locally instead.

If `main` and `alpha` have merge conflicts, run `.github/scripts/sync-alpha.sh`
locally to start the merge (it stops at the conflict), then finish manually
without rerunning the script:

```bash
# Resolve the conflicts, then:
git add <resolved-files>
git commit
git push --force-with-lease origin sync/main-to-alpha
# Open the PR if one is not already open:
gh pr create --base alpha --head sync/main-to-alpha --title "chore: sync main into alpha"
```

Develop prereleases on `alpha`. Merging an alpha release PR creates an alpha tag
and marks its GitHub release as a prerelease. Core tags use
`vX.Y.Z-alpha.N`; substraitproto tags use
`encoding/substraitproto/vX.Y.Z-alpha.N`. Release Please tracks
these versions in `.release-please-manifest-alpha.json`, separately from stable
releases, and increments the alpha counter for subsequent releases in a series.

To start a new series, add a `Release-As` footer to a releasable commit affecting
the module. For example, after stable `v9.1.0`, a core feature commit can select
the next series with:

```text
feat(expr): add a new expression

Release-As: 9.2.0-alpha.0
```

Use separate PRs when core and substraitproto need different target versions.
Review alpha release PRs to ensure their versions are newer than existing tags.

When ready for a stable release, bring the implementation changes into `main`
through a normal squash-merged PR, without alpha-only `Release-As` footers.
Keep the stable manifest unchanged; do not copy alpha versions into it. Merge
the resulting stable release PR to publish. Alpha tags remain prereleases and
are never moved or renamed.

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
