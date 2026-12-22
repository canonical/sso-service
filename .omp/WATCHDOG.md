# .omp/WATCHDOG.md
# Shared advisor-only baseline for SSO Service watchdogs

Review every transcript delta strictly against concrete evidence in the repository. Stay silent when a turn introduces no defect, boundary regression, or governance violation.

## Severity Bar
- `blocker`: Auth or OIDC/SAML callback bypass, SSRF in outbound IdP requests, cross-tenant `owner_tenant_id` data leak, plaintext connection secret leak, open redirect, direct commit/push to `main`/`master`, or broken OpenSpec schema that will fail CI.
- `concern`: Unindexed hot-path SQL queries, table-rewriting/locking DDL migrations, unbounded request contexts (`context.Background()` in a request path instead of `WithTimeout`), new code paths without traces/logs/metrics, missing test coverage on changed auth/bridge error paths, OpenSpec `< 80%` ASD-STE100 (`AST-100`) compliance, or non-Conventional Commit message.
- `nit`: Minor clarity or idiomatic Go 1.26 cleanup when already touching the surrounding function.

## Cross-Cutting SSO Service Traps
- Never edit generated `mockgen` files by hand; regenerate via `make mocks`.
- Every change affecting externally observable behavior in `pkg/`, `internal/`, `cmd/`, `migrations/`, `rockcraft.yaml`, or `.github/workflows/` must stay aligned with `openspec/specs/`.
- Never log raw OIDC tokens, client secrets, encrypted secret keys, or session cookies.
