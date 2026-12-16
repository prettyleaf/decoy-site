---
version: 1
slug: "web-index-html"
primary_target: "web/index.html"
related_targets: ["web/docs","web/status","web/changelog","web/contact","web/login"]
---

# Surface brief: public site (landing, docs, status, changelog, contact, sign-in)

Scope: every public page of the decoy service. Landing is Persuade; docs are Read; status and sign-in are Operate. One world across all of them.
Audience and job: a visitor checking what runs on the host must find a small, working developer service (telemetry ingest edge, invite-only) and leave. Actions: request access (contact form), sign in, read docs, check status.
Constraints: no external requests; every path answers plausibly; one brand with CHANGEME_* placeholders; English, UTC everywhere; no template-landing tells (gradient hero, icon-tile rows, empty slogans); no dead links.
Unresolved: none for the build.

## Direction contract

THESIS: The edge presents itself as its own front panel: one eight-cell segment alphabet carries every number and headline, lit against ghost cells. It refuses the category default of a split hero with a gradient, a code card and a row of icon tiles.

OWN-WORLD: Matte black ground #0a0a0a, panels #101010 with hairline dark-red borders; LED red #ff3b30 is the lit voice, unlit ghost segments #1e1918 sit behind every digit; amber #ffb400 means degraded and scoreboard green #00e060 means healthy, used only as state. DSEG7 and DSEG14 set display type and digits; a mono face, uppercase and tracked, sets labels, controls, the hero lede, code and table units. Long reading prose (docs, legal, changelog bodies, panel paragraphs) is set in Barlow Semi Condensed: mono at docs length fails the 65-75ch reading measure and reads as costume, so prose is the one place the mono voice steps aside. Docs-prose h2s stay in that face for the same reason; section headings on the home, status and error pages use DSEG14. Controls are bordered cells with a play glyph; active fills red with a soft glow.

STORY: The visitor understands this is a hosted log and event ingest edge in one region, invite-only; believes it is small, alive and documented (live counters, docs, status, changelog); does one of: request access, sign in, read docs.

FIRST VIEWPORT: Top bar: brand in segment letters, nav (Docs, Status, Changelog, Contact), Sign in cell at right. Left seven columns: two-line segment headline sized to fit the column (about 80px at 1440 wide), one line of mono subcopy, primary REQUEST ACCESS filled cell and READ THE DOCS outline cell. Right five columns: an EDGE panel for the region with events per second as the largest digits, p50 accept time and rejected share beneath, then four component rows (Ingest, Query, Dashboard, Edge) each with a green OK. The section below starts with the curl request and its 202 response.

FORM: Seven-segment display family (catalog challenger, chosen by the user over the assigned fourth grounded direction, Observation Sheet). seed: 810150ad3fc08122. Signature interaction: counters change by instant segment swap once a second, never sliding; an error blinks like an unset clock (the 404 page shows a blinking "Err", a refused form blinks its status cell twice). Kept disciplines: quickstart steps each annotate exactly one line; incident severity changes weight and size, not colour alone; docs body holds one calm measure. Reduced motion shows static values.

FINISH: unreviewed and undocumented is unfinished; this build ends with the finish review, the verdict, DESIGN.md, and every shipping raster carrying its provenance
