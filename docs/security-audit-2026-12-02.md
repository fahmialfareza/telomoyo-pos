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
- Login takes the same time for unknown usernames, and the rate limiter updates its counters atomically.
- Under heavy login load, password hashing sheds requests with a retryable "busy" response instead of queueing them indefinitely. A slow cache falls back to the database within half a second.
- Transaction search matches its input literally.
- QRIS payloads must end with their checksum element, matching the mobile parser.
- Operator tools require 12-character temporary passwords and an explicit confirmation, and no longer read a local `.env` implicitly. Unused secret settings were removed.

### Mobile (v1.2.1)

Shipped in build 27 to the Google Play internal testing track.

- External deep links into app routes are ignored.
- Exported sales CSV files are deleted on the next export, on logout and when switching business.
- Release builds refuse a non-https API address, and release builds and update publishes fail if one is configured.
- Crash reports are scrubbed of tokens, keys, payment payloads and phone numbers.
- CSV exports also neutralise formulas after leading whitespace or in full-width form.
- Sandbox recovery never overwrites or clears a newer login.
- Keys of permanently revoked terminals are deleted from the device.
- Bluetooth and location permissions use the printer module's narrower scope, and printer writes are size-capped.
- Release builds no longer include the extra development link scheme, and printer error details are shown as bounded plain text.

### Operations

- Weekly database backups are encrypted before upload. Older unencrypted backups were removed.
- Backups connect with a dedicated read-only database role limited to this project's database.
- Recent backups are protected by an object lock, so they cannot be deleted or overwritten before retention expires.
- Unused and development-only settings were removed from the production environment.
- The backup workflow runs with no GitHub token permissions.
- Release tags are restricted to repository administrators.
- Backend tests run packages sequentially, so the shared test database no longer causes flaky runs.
- CI actions and the Go build image are pinned to exact versions, and the PostgreSQL package key is verified by fingerprint.

### Dependencies

- `google.golang.org/grpc` → 1.83.1
- `drizzle-orm` → 0.45.2
- overrides for Expo CLI build tooling: `node-forge`, `cross-spawn`, `ws`, `terser`
- Expo SDK 58.1.1 patch updates

None of the advisories was reachable from production input. The remaining moderate advisories affect Jest test tooling only.
