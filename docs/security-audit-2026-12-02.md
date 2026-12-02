# Security audit: 2 Dec 2026

- **Tool:** Cloudflare `security-audit` skill, `standard` profile, static source review only (reviewed commit `f2e73e0`).
- **Dependency scanning:** Dependabot alerts and security updates are now enabled, with version updates configured in `.github/dependabot.yml`. `govulncheck` and `pnpm audit` were also run.

This repository is public, so this file lists only the outcome. Full details are kept in the maintainer's private audit notes.

## Outcome

- No confirmed vulnerabilities.
- The areas the 28 Oct quick pass skipped have now been reviewed: mobile deep links, on-device key and token storage, the Bluetooth printer module, the Sandbox reset lifecycle, and the operator tools.
- Both leads from 28 Oct are closed as documented, intended behaviour.
- A few leads depend on deployment settings and are being checked privately by the maintainer.
- Dependencies were updated in the same change:
  - `google.golang.org/grpc` → 1.83.1
  - `drizzle-orm` → 0.45.2
  - overrides for Expo CLI build tooling (`node-forge`, `cross-spawn`, `ws`, `terser`)

  None of the advisories was reachable from production input. The remaining moderate advisories affect Jest test tooling only.

- Coverage is complete. On 3 Dec, follow-up passes reviewed the mobile report export, background sync and the API transport, and found no issues.
