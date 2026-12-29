# Foundation hardening PR notes

## 0. Baseline

Branch fix/foundation-hardening, commit 5a76847 (6190d13 unavailable locally).
Go 1.26.4 windows/amd64. go vet ./... passed. go test -count=1 -cover ./...
passed once with no failures. HTTP handlers, GORM and Redis repositories,
and usecases reported 100% each. Other instrumented packages reported 0%.
A single run cannot establish flakiness. go test ./... -race -count=1
stopped before testing because CGO was disabled and no gcc was on PATH.
Repeat on a CGO-enabled runner before comparing race results.

## 1. Secure defaults

Require explicit secrets, origins and database TLS settings. Bearer tokens
remain the authentication mechanism. CSRF is an optional additional check.
Local Go tests include legacy hashes, password rules, literal binding, issuer
and expiry, CSRF cookie round trips, exact CORS origins and chunked bodies.

## 2. Integrity and access

Apply migration 3 after resolving conflicting records. Repository queries scope
Todo reads and mutations to the authenticated owner. Account details are
self-only and directory examples require development mode. The local isolated
PostgreSQL test exercises concurrent signup, unique violation translation,
soft deletion, ownership, explicit false updates and migration reversal.

## 3. Dependency boundaries

Auth accepts domain inputs. The user usecase owns its cache contract.
HTTP pagination metadata and GORM models live outside the domain.
Go tests passed with TEST_DATABASE_URL enabled after the conversion.
