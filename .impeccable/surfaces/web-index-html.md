---
version: 1
slug: "web-index-html"
primary_target: "web/index.html"
related_targets: ["web/docs","web/status","web/changelog","web/contact","web/login"]
---

# Surface brief: public site (landing, docs, status, changelog, contact, sign-in), variant B

Scope: every public page of the variant-B decoy. Landing is Persuade; docs are Read; status and sign-in are Operate. One world across all of them.
Audience and job: a visitor checking what runs on the host must find a small, working private package mirror (npm, PyPI, Go modules, OCI images; one region; invite-only) and leave. Actions: request access, sign in, read the setup docs, check status.
Constraints: no external requests; every path answers plausibly, including the registry protocol paths (/npm/, /pypi/simple/, /go/, /v2/); one brand with CHANGEME_* placeholders; English, UTC; no asset, cookie name, header set or error format shared with the main branch.
Unresolved: none for the build.

## Direction contract

THESIS: The category standard for a hosted package mirror, executed at the craft of package-hosting sites: a dark split hero whose right half is a working setup card, ecosystems in a row, plain docs. It refuses concept worlds and every trace of the main variant's segment and LED look.

OWN-WORLD: Deep navy ground #0b1020, raised panels #111a33 with hairline borders #26314f, one blue #2563eb for primary actions and links, text #e6e9f2 over muted #a9b1c7; state only: green #34d399 ok, amber #fbbf24 degraded, red #f87171 down. Hanken Grotesk sets UI, headings and prose; Spline Sans Mono sets commands and code (chosen by the user over Roboto Mono, which reads as overused; Source Code Pro was ruled out because its licence reserves the name "Source" for modified copies, and the site ships subset files). Radii 8 to 14px, one-pixel borders, no glow, no gradients.

STORY: The visitor understands this is a private pull-through mirror for four ecosystems in one region; believes it is small, maintained and in use (live region numbers, per-ecosystem docs, status history, changelog); does one of: request access, sign in, read the setup guide.

FIRST VIEWPORT: Nav: wordmark left; Docs, Status, Changelog, Contact; Sign in link and a blue Request access button right. Split hero: left a three-line headline about 56px (the setup card needs about 570px to hold its commands at 15px), one sentence of subcopy, Request access (filled) and Read the docs (outline). Right a terminal card with npm, pip, Go and Docker tabs, each showing the one-line config change and an install that ends "served from the REGION cache". Below the fold line: the ecosystem row, then live region numbers, then how a request is served.

FORM: The category standard, the standing exit, taken by the user on purpose; quality bar: package registry hosting sites. seed: b436d75ae4731734. Signature interaction: the setup card's ecosystem tabs switch command and output in place (arrow keys move between tabs); the region strip refreshes requests per second, egress and cache hit rate from /api/v1/region every five seconds, numbers changing without animation. Reduced motion keeps the values static.

FINISH: unreviewed and undocumented is unfinished; this build ends with the finish review, the verdict, DESIGN.md, and every shipping raster carrying its provenance
