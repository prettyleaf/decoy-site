# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Stack

Static pages plus a small backend (user's choice). Backend: Go, standard library only, single static binary (delegated: no runtime on the node, small attack surface, easy to sandbox under systemd). It sits behind the node's nginx, which terminates TLS on `127.0.0.1:1337` behind Xray REALITY (selfsteal); nginx proxies everything to the backend.

## Users

Two audiences, and only the second one is real:

1. **Apparent users** — engineers and CI systems at small teams who pull their dependencies (npm packages, PyPI wheels, Go modules, container images) through a hosted, invite-only package mirror instead of the public registries: faster installs, builds that survive an upstream outage, one place to pin and audit what was fetched. They never actually exist; the site has to look like it serves them.
2. **Actual visitors** — people and scanners checking what runs on the node's domain: censorship probers that open the site in a browser or crawl it, researchers, curious users who follow the domain. Their job is to decide whether this is a proxy. Success: they conclude it is an ordinary, slightly boring developer service and leave.

The operator (the person deploying nodes) is the third audience: they deploy the site with Ansible and fill in the placeholders.

## Product Purpose

A decoy website for selfsteal REALITY nodes (variant B of decoy-site): a believable developer-tool service whose every path answers the way a real, maintained service would. It exists so that the node's domain does not reveal a proxy through an empty page, a bare status code, or paths that all answer the same way.

Success: a manual check (browser, curl, a crawler) finds a coherent product — landing page, docs, status, changelog, legal pages, sign-in — and every request, including unknown paths, wrong methods, and API calls, gets a plausible, consistent answer.

## Positioning

The fictional product (user's choice): a hosted **package mirror** — a private pull-through cache for public registries (npm, PyPI, Go module proxy, OCI container images). Teams point their package managers and CI at their mirror URL; the mirror fetches from upstream once, keeps the artifact, verifies checksums, and serves it again from a nearby region. Registration is invite-only. Each node presents itself as one regional mirror of that service. This explains, without extra story, heavy traffic in both directions, many long-lived TLS connections from many addresses (CI fleets, laptops), and why almost everything behind it requires a token.

## Operating Context

- One brand on all nodes. Every brand-specific value in the repository is a placeholder named `CHANGEME_<ELEMENT>` (for example `CHANGEME_BRAND`, `CHANGEME_DOMAIN`, `CHANGEME_HOST`, `CHANGEME_REGION`, `CHANGEME_EMAIL`, `CHANGEME_COMPANY`) that the operator replaces through Ansible.
- Deployed by configuration management such as Ansible: the operator installs the binary and the `web/` directory, and fills the placeholders through an environment file or by replacing them in the files.
- The repository is published on GitHub as `decoy-site`; this variant lives on the branch `variant/b`, so an operator can run two fleets with two unrelated-looking sites. It must share no visible identity with the main branch's site (telemetry ingest, seven-segment world).
- Site language: English (an international developer service hosted in the EU).

## Capabilities and Constraints

- Every path answers adequately: pages render, unknown paths get a branded 404, wrong methods get 405 with `Allow`, API paths get JSON 401/404 with `WWW-Authenticate`, health and status endpoints return data, forms submit and get believable refusals (wrong password, invalid invite code, "if the account exists we sent an email").
- No real accounts, no stored user data, no outbound mail. Nothing a visitor submits is kept beyond rate-limit counters.
- No external requests from the page (no CDNs, fonts, analytics): everything is served from the node.
- Must not imitate any real company, product, or person.
- Undecided: the product's name and domain (placeholders), whether the operator wants per-node differences later.

## Brand Commitments

- The name and identity are placeholders filled by the operator.
- Variant B wears the category standard on purpose (user's choice, 2026-12-17): the arrangement visitors expect from a package-hosting service, at the craft level of package registry hosting sites. No conceptual world, no quirks; nothing shared with the main branch's look.

## Evidence on Hand

None. There are no real customers, testimonials, metrics, or press, and none may be fabricated as attributed quotes or logos of real companies. Plain product facts that are part of the fiction (regions, limits, API shape) are fine.

## Product Principles

1. **Boring is the goal.** The site should look like a competent small service, not like a showpiece that invites a second look.
2. **Consistency across every path.** Headers, error formats, wording, and timing agree everywhere; nothing answers in a way a real service would not.
3. **No dead ends that look like a mask.** Every link goes somewhere real within the site.
4. **Nothing to break into.** The backend accepts input only to refuse it; it stores nothing and reaches nothing.

## Accessibility & Inclusion

Standard WCAG 2.2 AA for public pages; a real service would meet it, and a sloppy one draws attention.
