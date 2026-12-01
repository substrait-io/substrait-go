# Releases

Core and `encoding/substraitproto` are versioned independently. Release Please
prepares a separate release PR for each module with releasable changes. All releases
come from `main`. Each module can publish stable releases or alphas independently.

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

Release PRs update the affected module changelogs and `.release-please-manifest.json`.
Publication does not modify files or create release-only commits.
Publishing multiple modules is not atomic; inspect the existing tags and
releases before retrying a failed workflow. Never delete or move published tags.

## Alpha releases

1. Before merging breaking development into `main`, add `"prerelease": true` to
   the affected module under `packages` in `release-please-config.json`. Keep
   `versioning` set to `prerelease` for both alpha and stable releases. For
   example, enable core alphas with:

   ```json
   ".": {
     "include-component-in-tag": false,
     "exclude-paths": ["encoding/substraitproto"],
     "prerelease": true
   }
   ```

2. Merge the implementation changes into `main` using Conventional Commits.
   Release Please calculates the first alpha from the last published version.
   Review the proposed version against existing tags. For example, a breaking
   change after core `v9.0.1` proposes `v10.0.0-alpha.0`.
   Update core's module path and imports to `/v10` before publishing that alpha.
3. Review and merge the module's release PR. It updates
   `.release-please-manifest.json`, creates the alpha tag, and marks the GitHub
   release as a prerelease. Subsequent releases increment the alpha counter.
   Substraitproto tags use `encoding/substraitproto/vX.Y.Z-alpha.N`.
4. When ready for stable, set the module's `prerelease` to `false` in a PR with
   a releasable commit message, such as `fix: prepare core for stable release`.
   Review and merge the resulting stable release PR. For example,
   `v10.0.0-alpha.2` becomes `v10.0.0`. Keep the versioning strategy unchanged.

Both phases use the same manifest. Let release PRs update it; do not reset it
when switching phases. Alpha tags remain prereleases and are never moved or
renamed. Avoid `Release-As` commit footers, which can affect later releases.
For an explicit version override, use a temporary `release-as` setting on the
module and remove it after that release is tagged.

Once `main` contains breaking development, fixes for the previous stable major
need a separate maintenance branch and release workflow. Before switching, retire
the release workflow on the old `alpha` branch and close its unmerged release
PRs. That branch retains its own workflow until it is updated or deleted. Keep
published tags and releases unchanged.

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
