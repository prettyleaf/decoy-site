# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Stack

Static pages plus a small backend (user's choice). Backend: Go, standard library only, single static binary (delegated: no runtime on the node, small attack surface, easy to sandbox under systemd). It sits behind the node's nginx, which terminates TLS on `127.0.0.1:1337` behind Xray REALITY (selfsteal); nginx proxies everything to the backend.

## Users

Two audiences, and only the second one is real:

1. **Apparent users** — engineers at small teams who ship telemetry (logs, metrics, events) from their apps to a hosted, invite-only ingest service and look at it in a dashboard. They never actually exist; the site has to look like it serves them.
2. **Actual visitors** — people and scanners checking what runs on the node's domain: censorship probers that open the site in a browser or crawl it, researchers, curious users who follow the domain. Their job is to decide whether this is a proxy. Success: they conclude it is an ordinary, slightly boring developer service and leave.

The operator (the person deploying nodes) is the third audience: they deploy the site with Ansible and fill in the placeholders.

## Product Purpose

A decoy website for selfsteal REALITY nodes: a believable developer-tool service whose every path answers the way a real, maintained service would. It exists so that the node's domain does not reveal a proxy through an empty page, a bare status code, or paths that all answer the same way.

Success: a manual check (browser, curl, a crawler) finds a coherent product — landing page, docs, status, changelog, legal pages, sign-in — and every request, including unknown paths, wrong methods, and API calls, gets a plausible, consistent answer.

## Positioning

The fictional product (delegated): a hosted **telemetry ingest service** — apps send logs and events to a regional ingest endpoint, teams read them in a dashboard. Registration is invite-only. Each node presents itself as one regional ingest edge of that service. This explains, without extra story, why the host keeps many long-lived TLS connections from many addresses and why almost everything behind it requires a token.

## Operating Context

- One brand on all nodes. Every brand-specific value in the repository is a placeholder named `CHANGEME_<ELEMENT>` (for example `CHANGEME_BRAND`, `CHANGEME_DOMAIN`, `CHANGEME_HOST`, `CHANGEME_REGION`, `CHANGEME_EMAIL`, `CHANGEME_COMPANY`) that the operator replaces through Ansible.
- Deployed by configuration management such as Ansible: the operator installs the binary and the `web/` directory, and fills the placeholders through an environment file or by replacing them in the files.
- The repository will be published on GitHub as `decoy-site`.
- Site language: English (an international developer service hosted in the EU).

## Capabilities and Constraints

- Every path answers adequately: pages render, unknown paths get a branded 404, wrong methods get 405 with `Allow`, API paths get JSON 401/404 with `WWW-Authenticate`, health and status endpoints return data, forms submit and get believable refusals (wrong password, invalid invite code, "if the account exists we sent an email").
- No real accounts, no stored user data, no outbound mail. Nothing a visitor submits is kept beyond rate-limit counters.
- No external requests from the page (no CDNs, fonts, analytics): everything is served from the node.
- Must not imitate any real company, product, or person.
- Undecided: the product's name and domain (placeholders), whether the operator wants per-node differences later.

## Brand Commitments

None yet: the name and identity are placeholders filled by the operator.

## Evidence on Hand

None. There are no real customers, testimonials, metrics, or press, and none may be fabricated as attributed quotes or logos of real companies. Plain product facts that are part of the fiction (regions, limits, API shape) are fine.

## Product Principles

1. **Boring is the goal.** The site should look like a competent small service, not like a showpiece that invites a second look.
2. **Consistency across every path.** Headers, error formats, wording, and timing agree everywhere; nothing answers in a way a real service would not.
3. **No dead ends that look like a mask.** Every link goes somewhere real within the site.
4. **Nothing to break into.** The backend accepts input only to refuse it; it stores nothing and reaches nothing.

## Accessibility & Inclusion

Standard WCAG 2.2 AA for public pages; a real service would meet it, and a sloppy one draws attention.
