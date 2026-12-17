# decoy-site · variant B

> This is the `variant/b` branch. It is a separate site from the one on `main`: a different product, look, assets, cookie names and error formats, so two fleets can run two decoys that do not look related. Choose one branch per fleet.

A complete, believable website for a server that needs an ordinary-looking front: the public site of a private, invite-only package mirror for npm, PyPI, Go modules and container images. Every path answers the way a maintained product would: pages, docs, a status page with history, a changelog, sign-in, password reset, an access-request form, `robots.txt`, `sitemap.xml`, `security.txt`, a JSON API, and the package-manager endpoints themselves (`/npm/`, `/pypi/simple/`, `/go/`, `/v2/`), which refuse without a token the way each protocol's clients expect.

It was built for selfsteal REALITY setups, where the node's own domain must show something more convincing than an empty page or a bare status code, but it works behind any nginx.

The backend is one Go binary with no dependencies outside the standard library. It keeps no accounts and stores nothing: forms are validated and then refused or acknowledged, counters and status history are computed from a seed and the clock.

## What answers what

| Path | Answer |
|---|---|
| `/`, `/docs/…`, `/status`, `/changelog`, `/contact`, `/login`, `/reset-password`, `/legal/…` | Pages. Wrong methods get `405` with `Allow`. |
| `/docs` → `/docs/`, `/status/` → `/status` | `301` to the canonical form |
| `/signup`, `/register`, `/pricing` | `302` to the access-request form |
| `/dashboard`, `/settings`, `/tokens`, `/orgs/…` | `302` to `/login?next=…` |
| `POST /login` | Always `401` after a realistic delay; `422` for bad fields; `429` after 8 tries in 15 minutes |
| `POST /reset-password` | `202`, "if this address has an account…" |
| `POST /contact` | `202`, request received (nothing is kept) |
| `/v2/…` | OCI distribution: `401` with `Docker-Distribution-Api-Version` and a `Bearer realm=…/v2/token,service,scope` challenge; `/v2/token` refuses basic auth |
| `/npm/…` | npm registry: `401 {"error": …}`; `/npm/-/ping` answers `200 {}` |
| `/pypi/simple/…` | PyPI: `401` with `Basic realm="pypi"` |
| `/go/…` | GOPROXY: `401` with `Basic realm="go"` |
| `/api/v1/…` | JSON `401` with `WWW-Authenticate: Bearer`, errors as `{"errors":[{status, code, title, detail}]}` |
| `/api/v1/health`, `/api/v1/region`, `/api/v1/status` | Public JSON: health, live regional numbers, status feed |
| anything else | Branded `404` page, or JSON `404` for JSON clients |

Forms work without JavaScript (the server re-renders the page with the result) and with it (the same answer arrives as JSON). They carry a CSRF token in the `__Host-xsrf` cookie.

## Placeholders

Brand-specific text in `web/` is written as `CHANGEME_<KEY>`:

| Key | Example |
|---|---|
| `CHANGEME_BRAND` | `Northfield Mirror` |
| `CHANGEME_HOST` | `mirror-1.example.com` (this server's hostname) |
| `CHANGEME_REGION` | `eu-central-2` |
| `CHANGEME_CITY` | `Frankfurt` |
| `CHANGEME_EMAIL` | `access@example.com` |
| `CHANGEME_COMPANY` | `Northfield Software GmbH` |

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
| `-version-label` / `SITE_VERSION` | `1.31.0` | release in the footer and API; keep it in step with the changelog |
| `SITE_SEED` | hash of `SITE_HOST` | seed for counters and incident history |
| `-access-log` / `SITE_ACCESS_LOG=1` | off | request log without addresses |

## Editing the site

Pages are Go `html/template` files in `web/templates/pages`, sharing `_layout.html`, `_header.html`, `_footer.html`, `_docs.html` (docs navigation) and `_icons.html`. The changelog in `web/templates/pages/changelog.html` is static; add an entry now and then so it does not age, and move `SITE_VERSION` with it.

## Licences

Code: MIT. Fonts in `web/static/fonts`: [Hanken Grotesk](https://github.com/marcologous/hanken-grotesk) and [Spline Sans Mono](https://github.com/SorkinType/SplineSansMono), both under the SIL Open Font License 1.1 (texts alongside), subset to Latin.
