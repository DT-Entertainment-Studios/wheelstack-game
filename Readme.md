# Wheelstack

Wheelstack is a two-player game set in a car workshop. Players drop wheels into a rack. Race to
connect four, or fill the rack and compare the number of lines each player has made.

## Local development

From the repository root, start the development stack with Docker Compose:

```sh
docker compose -f docker-compose-dev.yaml up
```

Once Vite and Go are ready, open [arteon](http://localhost:8000/) and
[beetle](http://localhost:8001/) in separate tabs. Create an online game as arteon.
Enter its code as beetle on port 8001. Following the original link would reuse port 8000
and play as arteon.

Caddy assigns these test identities by port without sign-in. Keep this stack on loopback
and never use it in production. Vite reloads frontend changes. Air rebuilds and restarts Go
on backend changes, clearing all games and invitations. Stop with Ctrl+C, then run:

```sh
docker compose -f docker-compose-dev.yaml down
```

## Production build and run

Use Go 1.27.3 or later and Node 26 with npm. From the repository root:

```sh
(cd frontend && npm ci && npm run build)
(cd backend && go run ./cmd/wheelstack)
```

The Go process listens on `127.0.0.1:8080` and serves `../frontend/build` from `backend/`.
Set `STATIC_DIR` to serve from another directory. Unset, empty, or whitespace-only means
the default. A non-empty value that is missing or not a directory fails at startup.
Keep that working directory and run one instance. All seats, invitations and rounds live in
memory. Restarting loses them.
The server has **no login implementation**. Missing or blank identity returns 401 on every route.

## Required production proxy

Place a trusted OAuth2 reverse proxy on the same host. Require sign-in for **all** paths, including
assets, `/room/*`, `/api/*`, `/presence` and `/play`. Strip any inbound `X-Forwarded-User` and
replace it with exactly one stable, nonempty, unique authenticated user ID (not the display name).
Use a non-sensitive ID suitable for showing to other players. Do not expose port 8080 to clients
or untrusted local processes. The application trusts this header, not a token or cookie.
Set `SOURCE_ADDRESS` (HOST:PORT) to override the listen address without a flag, for example
`SOURCE_ADDRESS=0.0.0.0:8080` binds all interfaces. An explicit `--source-address` flag
wins over the env var.
Terminate TLS at the proxy, validate Host, preserve the public Host and Origin, and forward WebSocket
upgrades on both socket paths, including query strings. Set the idle timeout above 60 seconds.
Do not cache responses. Serve at the origin root. Use one active tab per user.

For a separate production proxy test, stop the development stack first. With an existing
OAuth2 Proxy and a test OIDC provider, register
`http://localhost:8000/oauth2/callback` and configure the provider, client credentials, allowed
accounts and cookie secret in a private config file outside the repository. Use a provider whose
user claim is a stable ID. For example, with OAuth2 Proxy v7:

```sh
oauth2-proxy --config=/path/to/private.cfg --http-address=127.0.0.1:8000 \
  --redirect-url=http://localhost:8000/oauth2/callback --cookie-secure=false \
  --upstream=http://127.0.0.1:8080/ --pass-user-headers=true \
  --skip-auth-strip-headers=true --pass-host-header=true --proxy-websockets=true
```

Use insecure cookies **only** on isolated loopback for this test. Open `http://localhost:8000/`
in two browser profiles and sign in with separate test accounts. Verify the header is replaced even
if a client sends one. Never configure a public identity override, auth skip or fallback user.

## Verification

```sh
(cd frontend && npm ci && npm run check && npm run test -- --run && npm run build)
(cd backend && go build ./... && go test -race ./... && go vet ./...)
docker compose -f docker-compose-dev.yaml config -q
```

The Go tests include in-process HTTP and WebSocket clients with test identities. For manual
checks behind the proxy, follow the integration checks in [Spec.md](Spec.md). Local play uses
`/room/local`, resolved only against the authenticated account. Online links use `/room/ABCDEF`.
