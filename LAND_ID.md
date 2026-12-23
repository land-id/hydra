# Land id's Hydra fork

The default branch, `land-id`, builds the image we deploy. It includes Ory
Hydra through [4174065f](https://github.com/ory/hydra/commit/4174065ffb052799890f7480f5360a877a67ffc1)
on upstream `master`, 112 commits beyond the v26.2.0 release. This is an
unreleased upstream snapshot. Review migrations before promoting an image.

`.github/workflows/land-id-build.yml` builds `.docker/Dockerfile-local-build`
on every push to `land-id` and pushes it to the shared `ory-hydra` ECR
repository, tagged with the short commit SHA. argo-cd's
`argo/<env>/ory-hydra-values.yml` pins that tag per environment.

## What we carry on top of upstream

- **Dynamic client registration omits empty optional fields.** Hydra returned
  unset `client_uri`, `contacts`, etc. as `""`/`null`, which RFC 7591 clients
  like the MCP TypeScript SDK (Claude Code) reject. Ory fixed this in v26.3.10,
  which hasn't been released as open source.
- **Dependency bumps** for advisories `govulncheck ./...` reports as reachable,
  and the build pinned to a patched Go toolchain.
- This file and the build workflow.

Files we changed carry a "Modified by Land id" note under their license
header, as Apache 2.0 asks. Files that can't hold a comment (`go.sum` and the
test snapshots under `client/.snapshots/`) are covered by this list instead.
The cherry-picks above, being Ory's own code, weren't marked.

For PRs into `land-id`, `.github/workflows/land-id-modified-notice.yml` adds
the note to every modified file that lacks one (cherry-picks included) and
pushes it to the PR's branch. Label a PR `skip-modified-notice` to skip it,
e.g. one that moves to a new upstream release. Its pushes don't trigger other
workflows, so re-run checks after it if you need them on the final commit.

## Updating the fork

1. Fetch upstream and merge the reviewed commit into a branch based on
   `land-id`. Keep both parents when merging a sync so future comparisons
   recognize the upstream history.
2. Compare the result with upstream. Retain the registration behavior, the
   build and notice workflows, and patched dependencies. Only mark files that
   Land id changed relative to upstream.
3. Run the client registration tests and the short Go suite, scan the binary
   entry point with `govulncheck`, and verify migrations on a staging database.
4. Open a pull request into `land-id`. For individual upstream fixes, use
   `git cherry-pick -x` on a review branch and record the upstream commit.
