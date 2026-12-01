# Releases

Release Please prepares separate release PRs for core and
`encoding/substraitproto`. `main` publishes stable versions; `alpha` publishes
prereleases. Encoder-only changes do not bump core.

| Module | Tag |
| --- | --- |
| Core | `vX.Y.Z` |
| Encoder | `encoding/substraitproto/vX.Y.Z` |

Alpha tags add `-alpha.N` to the version.

## Branches and breaking changes

- Target compatible changes at `main`. Breaking changes and work that needs
  alpha APIs go to `alpha`.
- Declare breaks with `!` in the Conventional Commit PR title or a
  `BREAKING CHANGE:` / `BREAKING-CHANGE:` footer in the PR body. Preserve the
  declaration in the squash commit message.
- The API checks compare both modules' exported Linux Go APIs against the target
  branch. Declare behavioral and wire-format breaks manually; API checks cannot
  detect them.
- `Release-As` commit footers are forbidden. Use the alpha config to select a
  prerelease series so its override does not affect stable releases.
- Squash merge individual PRs. Use regular merge commits to sync `main` into
  `alpha` and promote `alpha` into `main`.

## Publish a release

1. Merge changes using [Conventional Commits](https://www.conventionalcommits.org/).
2. Review the release PR's version, changelog, and module path. Even an alpha
   such as `v10.0.0-alpha.0` requires core's `/v10` module path and imports.
   Release Please does not update or validate these paths
   ([#133](https://github.com/substrait-io/substrait-go/issues/133)).
3. Test each affected module with `GOWORK=off`. The local workspace can hide
   missing dependency updates. See
   [cross-module development](CONTRIBUTING.md#cross-module-development).
4. Ensure CI passes, then merge the release PR to create its tag and GitHub
   release. With the current `GITHUB_TOKEN`, close and reopen bot-created release
   PRs to trigger CI.

Modules publish independently. Check existing tags and releases before retrying
failures. Never move or delete published tags.

## Develop an alpha series

1. Keep `alpha` up to date with `main`. Select each affected package's first
   version with `release-as` in `release-please-config-alpha.json`. The next
   series is core `10.0.0-alpha.0` and encoder `0.2.0-alpha.0`.
2. Merge core's breaking changes into `alpha`. Update its major-version module
   path, imports, and coverage references before publishing. Keep the encoder
   on its existing published dependency until the new core alpha is available.
3. Publish core first. Remove its `release-as` setting after the first alpha is
   tagged; leaving it set keeps selecting that exact version.
4. Update the encoder's core imports and dependency to the published core alpha.
   Test and merge into `alpha`, then publish the encoder alpha. Remove its
   `release-as` setting after its first alpha is tagged.
5. Test in consumers and publish more alphas as needed. Release Please advances
   the alpha counter once the overrides are removed.

Keep manifests as records of released versions. Do not edit them to choose the
next version or copy alpha versions into the stable manifest.

## Promote to stable

1. Sync `main` into `alpha`, test, and open an `alpha` → `main` promotion PR with
   a breaking title such as `feat!: promote the next major release`.
2. After review and all other required checks pass, an admin bypasses
   `Breaking change routing` and merges with a regular merge commit.
3. Publish stable core first. Update the encoder to depend on that stable core,
   test with `GOWORK=off`, then publish stable encoder.
4. Merge `main` back into `alpha`. Select a new series before publishing more
   alphas.

## Required repository settings

- Require `Breaking change routing` on `main`.
- Require `Go API compatibility (core)` and
  `Go API compatibility (substraitproto)` on both branches.
- Allow regular merge commits and admin bypass for reviewed promotions. Neither
  branch should require linear history.
