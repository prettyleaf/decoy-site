# decoy-site

A complete, believable website for a server that needs an ordinary-looking front: the public site of a small, invite-only telemetry ingest service. Every path answers the way a maintained product would: pages, docs, a status page with history, a changelog, sign-in, password reset, an access-request form, `robots.txt`, `sitemap.xml`, `security.txt`, and a JSON API that refuses tokens with proper `401`, `404` and `405` answers.

It was built for selfsteal REALITY setups, where the node's own domain must show something more convincing than an empty page or a bare status code, but it works behind any nginx.

The backend is one Go binary with no dependencies outside the standard library. It keeps no accounts and stores nothing: forms are validated and then refused or acknowledged, counters and status history are computed from a seed and the clock.

## What answers what

| Path | Answer |
|---|---|
| `/`, `/docs/…`, `/status`, `/changelog`, `/contact`, `/login`, `/reset-password`, `/legal/…` | Pages. Wrong methods get `405` with `Allow`. |
| `/docs` → `/docs/`, `/status/` → `/status` | `301` to the canonical form |
| `/signup`, `/register`, `/pricing` | `302` to the access-request form |
| `/dashboard`, `/app`, `/settings`, `/projects/…` | `302` to `/login?next=…` |
| `POST /login` | Always `401 Incorrect email or password.` after a realistic delay; `422` for bad fields; `429` after 8 tries in 15 minutes |
| `POST /reset-password` | `202`, "if an account exists…" |
| `POST /contact` | `202`, request received (nothing is kept) |
| `/v1/events`, `/v1/batch`, `/v1/logs`, `/v1/query`, `/api/v1/…` | JSON `401` with `WWW-Authenticate: Bearer`, distinguishing missing, malformed and unknown tokens; CORS preflight on ingest routes |
| `/api/v1/health`, `/api/v1/edge`, `/api/v1/status` | Public JSON: health, live counters, status page feed |
| anything else | Branded `404` page, or JSON `404` for JSON clients |

Forms work without JavaScript (the server re-renders the page with the result) and with it (the same answer arrives as JSON). They carry a CSRF token in a `__Host-` cookie.

## Placeholders

Brand-specific text in `web/` is written as `CHANGEME_<KEY>`:

| Key | Example |
|---|---|
| `CHANGEME_BRAND` | `Northwind Ingest` |
| `CHANGEME_HOST` | `edge-1.example.com` (this server's hostname) |
| `CHANGEME_REGION` | `eu-north-1` |
| `CHANGEME_CITY` | `Stockholm` |
| `CHANGEME_EMAIL` | `hello@example.com` |
| `CHANGEME_COMPANY` | `Northwind Labs AB, Stockholm` |

Fill them in one of two ways:

- **Environment** (simplest): set `SITE_BRAND`, `SITE_HOST`, … (see `deploy/site.env.example`). The server substitutes them when it starts.
- **Files**: replace the tokens in `web/` yourself, for example with Ansible's `replace` module, and leave the variables unset.

Pick your own brand. Every deployment that keeps the defaults looks the same, and the point of a decoy is not to look like other decoys.

## Run locally

```sh
make run          # builds and serves http://127.0.0.1:8088 with sample values
make test
```

## Deploy

1. `make dist` builds `dist/decoy-site-<version>-linux-{amd64,arm64}.tar.gz`.
2. On the server: binary to `/usr/local/bin/decoy-site`, `web/` to `/usr/local/share/decoy-site/web`, `deploy/site.env.example` to `/etc/decoy-site/site.env` (filled in), `deploy/decoy-site.service` to `/etc/systemd/system/`, then `systemctl enable --now decoy-site`.
3. Point nginx at it: `deploy/nginx-site.conf` shows a vhost for a loopback `proxy_protocol` listener behind REALITY. The backend listens on `127.0.0.1:8088` (or `-listen unix:/path.sock`).

The unit runs with `DynamicUser`, a read-only file system and a narrow system-call filter. The backend reads `X-Real-IP` only to rate-limit forms in memory; it never logs client addresses (`-access-log` logs method, path, status and duration).

## Options

| Flag / variable | Default | |
|---|---|---|
| `-listen` / `SITE_LISTEN` | `127.0.0.1:8088` | `host:port` or `unix:/path` |
| `-root` / `SITE_ROOT` | `web` | directory with `templates/` and `static/` |
| `-version-label` / `SITE_VERSION` | `2.19.3` | version in the footer and API |
| `SITE_SEED` | hash of `SITE_HOST` | seed for counters and incident history |
| `-access-log` / `SITE_ACCESS_LOG=1` | off | request log without addresses |

## Editing the site

Pages are Go `html/template` files in `web/templates/pages`, sharing `_layout.html`, `_header.html` and `_footer.html`. Segment-display type comes from two helpers: `{{seg7 "12.5" 4}}` and `{{seg14 "TEXT" 0}}` render the lit value over its unlit cells, padded to the given number of cells. The changelog in `web/templates/pages/changelog.html` is static; add an entry now and then so it does not age.

## Licences

Code: MIT. Fonts in `web/static/fonts`: [DSEG](https://github.com/keshikan/DSEG), [JetBrains Mono](https://github.com/JetBrains/JetBrainsMono) and [Barlow](https://github.com/jpt/barlow), all under the SIL Open Font License 1.1 (texts alongside).
