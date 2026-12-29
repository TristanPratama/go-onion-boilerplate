# Go Onion Boilerplate

A Go REST API example with Gin, PostgreSQL, GORM and optional Redis. Domain
interfaces isolate usecases from HTTP requests and persistence models.

## Local setup

Install Go 1.26.12 or a compatible patched Go 1.26 toolchain, GNU Make,
Docker Compose v2 and Python 3. From a clean clone, run the following.
The first command creates a new .env with four independent random values.
It refuses to overwrite an existing file.

```sh
python -c "import pathlib,secrets,re; s=pathlib.Path('.env.example').read_text(); open('.env','x').write(re.sub(r'(?m)^(JWT_SECRET|CSRF_SECRET|DB_PASSWORD|REDIS_PASSWORD)=$',lambda m:m.group(0)+secrets.token_hex(32),s))"
docker compose up -d --wait
make migration-up
make run
```

Use http://localhost:8081/healthz and http://localhost:8081/readyz.
The first checks the HTTP process. Readiness checks PostgreSQL and enabled
Redis within two seconds and returns 503 on failure. Both bypass rate limits.
Development Swagger UI is at http://localhost:8081/swagger/index.html
and uses Swagger 2.0. Run `make swagger` to regenerate it.

Run `docker compose stop` to stop the local services. Data persists in named
volumes. Changing DB_PASSWORD after initialization also requires changing
the database role password. Keep generated passwords URL-safe for Make.

## Configuration

See [.env.example](.env.example) for the complete variable list. Existing
environment variables take precedence. Never commit .env. Generate each
secret independently from at least 32 random bytes. JWT_SECRET and CSRF_SECRET
are mandatory even when CSRF is off. Rotating them invalidates existing tokens.

* Use APP_MODE=production outside development and configure DB_SSLMODE=verify-full
  with a trusted PostgreSQL certificate. The local example disables TLS.
  Use the same DB_SSLMODE for application and migrations.
* REDIS_ENABLED defaults to true. Set it to false to skip Redis initialization
  and caching and use per-process rate limits. With Redis enabled set REDIS_ADDR
  and credentials as needed. Compose requires REDIS_PASSWORD. Distributed
  rate limits require shared Redis. RATE_LIMIT_PERIOD uses Go duration syntax.
* CORS_ALLOW_ORIGINS accepts comma-separated exact origins including scheme
  and port. An empty list grants no cross-origin access. Credentials are off
  by default. HTTP_BODY_LIMIT is in bytes and defaults to 1 MiB.
* New passwords require at least eight characters with upper and lowercase
  letters and a digit, up to 72 bytes. Input strings are preserved. Escape
  untrusted text at the HTML rendering boundary.

## API

POST JSON containing email and password to `/api/v1/signup` then
`/api/v1/signin`. Send the returned `data.token` as
`Authorization: Bearer <token>`. JWT_TOKEN_EXPIRATION is in hours. Sign in
again after expiry. Authentication uses the Authorization header exclusively.

With CSRF_ENABLED=true, first GET `/csrf-token`, retain its cookie and send
`data.csrf_token` as X-CSRF-Token on unsafe methods, including signup and
signin. The cookie lifetime is 3600 seconds. Configure CSRF_TRUSTED_ORIGINS
for other browser origins, enable CORS credentials when needed and use
HTTPS. For local HTTP only, set CSRF_SECURE=false.

| Endpoint under /api/v1 | Methods | Access |
| --- | --- | --- |
| /todo | GET, POST | Signed-in user's collection |
| /todo/{id} | GET, PUT, DELETE | Owner |
| /user/{id} | GET, PUT, DELETE | Own account |
| /user | GET, POST | Development only, authenticated |
| /user/all | GET | Experimental unpaginated development example, authenticated |

The standalone AES and file response helpers are experimental examples
outside the application flow. Review them before use.

## Migrations and checks

Use `make migration-create name=example`, `make migration-up` and
`make migration-down` (one step). Back up existing data first. Migration 3
rejects duplicate active emails (case-sensitive), blank required fields,
invalid email lengths and null timestamps. Correct conflicting rows before
retrying. Rolling back removes the constraints and active-email index.

Run `go vet ./...`, `go test -race -count=1 -cover ./...` (requires CGO and
a C compiler), `make mock` and `docker build -t onion .`. Set TEST_DATABASE_URL
to a disposable PostgreSQL URL with schema creation privileges to include
the concurrent signup and migration tests. Each run uses a temporary schema.
CI also checks formatting, dependency boundaries, golangci-lint and govulncheck.
Require the Foundation workflow's checks job in the main branch ruleset.
See [hardening notes](docs/hardening.md) for verification and release gates.
