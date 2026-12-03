# Security audit: 2–3 Dec 2026

- **Tool:** Cloudflare `security-audit` skill, `standard` profile, static source review only (reviewed commit `f2e73e0`). Coverage is complete: the final coverage reviews found no unreviewed areas.
- **Dependency scanning:** Dependabot alerts and security updates are enabled, with version updates configured in `.github/dependabot.yml`. `govulncheck` and `pnpm audit` were also run.

This repository is public, so this file lists only the outcome. Full details are kept in the maintainer's private audit notes.

## Outcome

- No confirmed vulnerabilities.
- The areas the 28 Oct quick pass skipped have now been reviewed: mobile deep links, on-device key and token storage, the Bluetooth printer module, the Sandbox reset lifecycle, and the operator tools. Follow-up passes on 3 Dec also reviewed the mobile report export, background sync and the API transport.
- Both leads from 28 Oct are closed as documented, intended behaviour.
- The leads that depended on deployment settings have been checked and addressed (see below).

## Changes made after the audit

### Backend

- Sessions whose account was cut off (password recovery, access change, deactivation) can only log out. They can no longer list or switch business contexts.
- Signed offline operations are accepted only from the account that created them.
- Bearer sessions expire after an absolute lifetime (`SESSION_MAX_AGE`, 90 days by default).
- Transaction exports have a 10,000-line cap and a 370-day range. An oversized export returns a clear error instead of being silently cut off.
- The production proxy configuration now gives the login rate limiter the real client address.

### Mobile (v1.2.1)

- External deep links into app routes are ignored.
- Exported sales CSV files are deleted on the next export, on logout and when switching business.
- Release builds refuse a non-https API address, and release builds and update publishes fail if one is configured.
- Crash reports are scrubbed of tokens, keys, payment payloads and phone numbers.

### Operations

- Weekly database backups are encrypted before upload. Older unencrypted backups were removed.
- The backup workflow runs with no GitHub token permissions.
- Release tags are restricted to repository administrators.
- Backend tests run packages sequentially, so the shared test database no longer causes flaky runs.

### Dependencies

- `google.golang.org/grpc` → 1.83.1
- `drizzle-orm` → 0.45.2
- overrides for Expo CLI build tooling: `node-forge`, `cross-spawn`, `ws`, `terser`
- Expo SDK 58.1.1 patch updates

None of the advisories was reachable from production input. The remaining moderate advisories affect Jest test tooling only.
