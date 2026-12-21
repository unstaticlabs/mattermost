# Update log

Write the newest entry at the top. Each entry gives the target, the
decisions about the STOP and REVIEW items, and the result.

## 2026-12-21: Update to 12.2.1

- **Base:** `v12.2.1` (branch `usl/v12.2.1`). Production runs `12.1.1`,
  image `sha-169258f`.
- **Target:** final tag `v12.2.1` (`24c611d`). It has 424 commits after
  `v12.1.1`. `v12.1.2` is older than `v12.2.1`, and `v12.2.1` is the newest
  final release.
- **Branch:** `v12.2.1` plus the USL commits of `usl/v12.1.1`. The empty
  commit that started the image build for 12.1.1 is not on the new branch.
  Two conflicts, both clear:
  - `server/config/client.go`: upstream removed `CWSURL` from the limited
    config. The USL lines for the OpenID button stay. `CWSURL` stays
    removed.
  - `.github/workflows/docs-preview-fork.yml`: upstream removed the job
    `update-initial-status`. Only the USL guard on the job `deploy` stays.
- **New USL change:** the upstream Dockerfile now starts from the
  Chainguard images of the mattermost.com organisation. Only Mattermost
  can pull them (`unauthorized`). `usl-image.yml` gives the public
  Chainguard images in their place, with pinned digests, as the comment
  in the Dockerfile tells. The public package repository has all the
  packages that the Dockerfile installs. Refresh the digests at each
  update.

### Decisions

- STOP, accepted: `server/channels/app/oauth.go` and
  `server/channels/web/oauth.go`. `CompleteOAuth`, `LoginByOAuth`, and
  `CreateOAuthUser` also return if they created the user, for the audit
  log. The token response is now read with a limit of 1 MiB. The provider
  interface does not change, so the USL provider compiles without a
  change.
- STOP, accepted: `server/config/client.go` moves many values from the
  limited config to the full config. The OpenID button values stay in the
  limited config (F2).
- STOP, accepted: the feature flags `SamlResponseXMLLimits`,
  `WebSocketFrameLimits`, and `ContentTypeHeaderLimit` are `true`. They
  are security limits on request size. Keep them on.
- STOP, accepted: the feature flag `PropertyFieldPermissionsV3` is `true`.
  It changes the payload of the property fields, and adds no feature for
  the users. Upstream converts the stored settings also when it is off.
- REVIEW, accepted: `RestrictUnauthenticatedWebappPlugins` is `true` for a
  new install only. An app migration sets it to `false` on an existing
  install, so nothing changes.
- REVIEW, accepted: `login.tsx` shows the guest magic link only with a
  guest licence. The OpenID button does not change.
- REVIEW, accepted: `server/build/Dockerfile` changes the base from
  distroless Debian to Chainguard Wolfi, and the final stage starts
  `FROM scratch`. The user is still `2000`, and `mmctl` for the
  healthcheck is still in `/mattermost/bin`. See the new USL change above.
- REVIEW, accepted: `server/build/release.mk` changes only the FIPS checks
  and the config generator. The USL build is not FIPS.
- REVIEW: prepackaged Calls goes to v1.12.7, Jira to v5.1.1, Playbooks to
  v2.12.3, Agents to v2.13.0, Boards to v10.2.0, and MS Calendar to
  v2.0.1. Automatic prepackaged installs are off, so the server keeps
  the plugins that it has.
- Database: migrations `000236` to `000241`, `000243`, and `000244` are
  new. Back up the database before the deploy. Without the backup, you
  cannot go back to `sha-169258f`.
- Workflows: the new upstream workflows run on pull requests, on
  `master`, or by hand. `generate-changelog.yml` has a new schedule, but
  its first job runs only in `mattermost/mattermost`. No workflow runs on
  a push to `usl/**`.
- Denylist: no match.

### Tests

- `go test ./channels/app/oauthproviders/... ./config/` passes. The
  `config` tests used a temporary `postgres:17-alpine` container.
- `GOOS=linux GOARCH=amd64 go build ./cmd/mattermost` passes.
- `git diff --stat v12.2.1..usl/v12.2.1 -- server/enterprise` is empty
  (F4).
- `usl/check-upstream.sh --no-fetch v12.2.1` on the new branch: nothing
  stops the update.
- Not done yet: the deploy and the checks in `features.md`.

## 2026-12-07: Update to 12.1.1

- **Base:** `v12.1.1` (branch `usl/v12.1.1`). Production runs `12.1.0`,
  image `sha-2d3d0f3`.
- **Target:** final tag `v12.1.1` (`e3b9a7f`). It has 38 commits after
  `v12.1.0`. Most are security fixes (websocket, session, file upload,
  markdown parser, OpenPGP signatures, config write access).
- **Branch:** `v12.1.1` plus the USL commits of `usl/v12.1.0`. This
  includes the voice notes commit of PR #2. The merge commit of PR #2 adds
  no content, so the cherry-pick skips it. No conflict. The USL diff is
  the same as on `usl/v12.1.0`.

### Decisions

- No STOP item.
- REVIEW, accepted: `server/public/model/config.go` adds the access tag
  `manage_system_write` to `SiteURL` and to the SMTP settings. Only
  `manage_system` or local mode can write them now. It also removes empty
  plugin state entries. No new default, and no change to `OpenIdSettings`.
- Feature flags, defaults, prepackaged plugins, workflows: no change.
- Database: no new migration. The old image `sha-2d3d0f3` can run on the
  database again. Back up the database before the deploy all the same.
- Denylist: no match.

### Tests

- `go test ./channels/app/oauthproviders/... ./config/` passes. The
  `config` tests need a local PostgreSQL. A temporary `postgres:17-alpine`
  container with the test settings of `server/build/docker-compose.common.yml`
  gave it.
- `go build ./cmd/mattermost` passes for darwin/arm64 and linux/amd64.
- `usl/check-upstream.sh --no-fetch v12.1.1` on the new branch: nothing
  stops the update.
- Not done yet: the image build, the deploy, and the checks in
  `features.md`.

## 2026-11-12: Update to 12.1.0

- **Base:** `v12.1.0` (branch `usl/v12.1.0`). Production runs `12.0.2`,
  image `sha-b82e041`.
- **Target:** final tag `v12.1.0`. GitHub still marks the release as a
  pre-release, but `v12.1.0-rc4` and `v12.1.0` are the same commit.
- **12.0.2 fixes:** `v12.1.0` contains all the security and migration fixes
  of `v12.0.2`. Only release-only commits (version bumps, an E2E change) are
  not in `v12.1.0`. The brotli update is in `v12.1.0` as v1.2.7.
- **Branch:** `v12.1.0` plus the three USL commits. The USL diff is the same
  as on `usl/v12.0.0`. One conflict in this file only.

### Decisions

- STOP, accepted: `server/einterfaces/oauthproviders.go` adds the optional
  interface `OAuthClaimsProvider`. `OAuthProvider` does not change, so the
  USL provider compiles without a change.
- STOP, accepted: `server/channels/app/oauth.go` and
  `server/channels/web/oauth.go` pass an `OAuthAuthorization` struct in
  place of three values. The flow and the provider calls stay the same.
  `oauthAuthorizationScope` adds `AdditionalScopes` only when it is set.
- STOP, accepted: the feature flag `OpenIdAttributeSync` is `true`. The sync
  returns before it calls the provider when no attribute mapping exists.
  The server has no mapping, so nothing changes. If you add a mapping, the
  log shows "the identity provider cannot report claims".
- STOP, accepted: `server/config/client.go` adds `EnableFileSearch` to the
  full client config. The USL change is in the limited config (F2).
- REVIEW, accepted: `EnableFileIndexing` is `true` by default. It is an
  Elasticsearch setting, and the server has no Elasticsearch.
- REVIEW: prepackaged Calls goes to v1.12.6, Boards to v10.1.0, Dataminr to
  v3.0.0. ServiceNow is removed. The server does not use ServiceNow, and
  automatic prepackaged installs are off.
- Database: migrations `000230` to `000235` are new. Back up the database
  before the deploy.
- Workflows: the new docs workflows are on pull requests or manual. None
  runs on a push to `usl/**` or on a schedule.

### Tests

- `go test ./channels/app/oauthproviders/... ./config/` passes.
- `go build ./cmd/mattermost` passes.

## 2026-11-12: Prepare the 12.0.2 security patch

- **Base:** `v12.0.0`, with the USL OpenID provider and documentation commits
  retained on `usl/v12.0.0`.
- **Target:** official final tag `v12.0.2` at
  `13ae6c4cf1a8e73c35a4f0c8816a505506c7acdd`.
- **Integration:** merge the exact patch tag into a feature branch targeting the
  existing USL release branch. This retains upstream and downstream ancestry;
  no major or minor version change, live deployment, or release tag is included.
- **Preflight:** no STOP items, conflicts, or denylist matches. The custom
  provider, provider interface, OAuth flow and unlicensed client-button files
  are unchanged by this patch range.
- **Makefile review:** retain upstream's Dataminr prepackaged plugin update from
  2.0.0 to 3.0.0 and generated-test targets. This does not change persisted plugin
  activation settings. Confirm the enabled plugin set during the coordinated
  deployment checks.
- **Defaults:** the new `EnforceLogPathRoot` feature flag remains off by upstream
  default. No newly enabled feature flag or true configuration default was found.
- **Database:** migration `000242` restores the legacy `AttributeView`; the patch
  also repairs the existing `000216`, `000217` and `000223` migration paths. A
  qualified database/configuration backup is required before deployment. Image
  rollback alone is not the recovery plan after a database migration.
- **Workflow review:** the five changed upstream E2E workflows are manual,
  reusable, or limited to upstream CI/merge/release dispatch. They add no push
  trigger for `usl/**` and no schedule. The USL image publisher is unchanged.
- **Qualification:** the native OpenID provider and configuration suites pass
  against disposable PostgreSQL 18.6. Migration `000216`, `000217`, `000223`
  and `000242`, one-time cloud login, login-device token, log-path, remote-cluster,
  client-route and
  token-store regressions pass. An independent route probe fails on the old
  release, passes with this patch and fails when the route fix is removed. The
  native Linux amd64 Team Edition server build passes without Enterprise code.
  Focused upload-policy API, scheduled-post, thread-move and login-cookie checks
  also pass in native isolated parallel mode, using the same disposable database.
- **Fork CI compatibility:** preserve upstream's public regular Server CI and
  docs builds. Restrict private FIPS/Chainctl bootstrap, Docker Hub publication
  and AWS documentation preview/cleanup to `mattermost/mattermost`. A same-repo
  pull request on the USL fork does not have upstream's private identities.
  Use standard `ubuntu-latest` for USL's normal sharded server tests; keep the
  upstream larger-runner label for the upstream repository. The USL GHCR
  publisher and Team Edition product behavior are unchanged.
- **Remaining rollout checks:** qualify the database/configuration backup, build
  and inspect the published Team Edition image, then confirm F1–F4 runtime login,
  enabled plugins and image version during the coordinated deployment. Local
  preparation is not deployment proof.

## 2026-10-21: Check only, no update

- **Base:** `v12.0.0` (branch `usl/v12.0.0`). Production runs `12.0.0`,
  build `usl-39053810178`.
- **Result:** No update. Upstream has no final release after `v12.0.0`.

### `upstream/release-12.0`: the coming 12.0.1

Upstream has 6 commits after `v12.0.0`. It set the patch version to
`12.0.1`, but it did not tag `v12.0.1` yet.

- No STOP item. The USL commit applies without a conflict.
- New feature flag `EnforceLogPathRoot`, off by default.
- The prepackaged Dataminr plugin goes from v2.0.0 to v3.0.0.
- No database migrations.
- Only the end-to-end test workflows changed.

### `v12.1.0-rc1`: a release candidate

- STOP, accepted: `server/config/client.go` gets one new line,
  `EnableFileSearch`, in `GenerateClientConfig`. The USL change is in
  `GenerateLimitedClientConfig`, so it does not change F2.
- STOP, accepted: `server/channels/web/oauth.go` corrects the id of an
  error text (`singup` to `signup`). It does not change F1.
- The USL commit applies without a conflict.
- New feature flag `HealthDashboard`, off by default.
- New setting `EnableFileIndexing`, `true` by default. It is an
  Elasticsearch setting. Decide in the 12.1 update if you want it off.
- Prepackaged plugins: Calls goes from v1.12.5 to v1.12.6, and upstream
  removes ServiceNow.
- 4 new database migrations (`000230` to `000235`). Back up the database
  before the update.
- Some documentation workflows changed or are new in the fork.
