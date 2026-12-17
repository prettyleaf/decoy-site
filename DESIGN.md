---
name: CHANGEME_BRAND
description: A private, invite-only regional package mirror for npm, PyPI, Go modules and container images.
colors:
  navy-ground: "#0b1020"
  navy-band: "#0d142a"
  panel: "#111a33"
  panel-raised: "#152042"
  hairline: "#26314f"
  hairline-strong: "#34416b"
  hairline-hover: "#4a5888"
  text: "#e6e9f2"
  text-muted: "#a9b1c7"
  text-dim: "#8590ad"
  primary: "#2563eb"
  primary-deep: "#1d4ed8"
  link: "#8db5ff"
  link-hover: "#b3cdff"
  state-ok: "#34d399"
  state-warn: "#fbbf24"
  state-bad: "#f87171"
typography:
  display:
    fontFamily: "Hanken Grotesk, system-ui, -apple-system, Segoe UI, sans-serif"
    fontSize: "clamp(38px, 3.9vw, 56px)"
    fontWeight: 700
    lineHeight: 1.05
    letterSpacing: "-0.03em"
  page-title:
    fontFamily: "Hanken Grotesk, system-ui, -apple-system, Segoe UI, sans-serif"
    fontSize: "clamp(34px, 3.6vw, 46px)"
    fontWeight: 700
    lineHeight: 1.15
    letterSpacing: "-0.028em"
  headline:
    fontFamily: "Hanken Grotesk, system-ui, -apple-system, Segoe UI, sans-serif"
    fontSize: "clamp(28px, 3vw, 38px)"
    fontWeight: 700
    lineHeight: 1.15
    letterSpacing: "-0.025em"
  title:
    fontFamily: "Hanken Grotesk, system-ui, -apple-system, Segoe UI, sans-serif"
    fontSize: "19px"
    fontWeight: 700
    lineHeight: 1.15
    letterSpacing: "-0.015em"
  metric:
    fontFamily: "Hanken Grotesk, system-ui, -apple-system, Segoe UI, sans-serif"
    fontSize: "30px"
    fontWeight: 650
    lineHeight: 1.15
    letterSpacing: "-0.02em"
    fontFeature: "tnum"
  lead:
    fontFamily: "Hanken Grotesk, system-ui, -apple-system, Segoe UI, sans-serif"
    fontSize: "20px"
    fontWeight: 400
    lineHeight: 1.5
  body:
    fontFamily: "Hanken Grotesk, system-ui, -apple-system, Segoe UI, sans-serif"
    fontSize: "16px"
    fontWeight: 400
    lineHeight: 1.6
  label:
    fontFamily: "Hanken Grotesk, system-ui, -apple-system, Segoe UI, sans-serif"
    fontSize: "14px"
    fontWeight: 600
    lineHeight: 1.6
  code:
    fontFamily: "Spline Sans Mono, ui-monospace, SFMono-Regular, Menlo, monospace"
    fontSize: "13.5px"
    fontWeight: 400
    lineHeight: 1.75
  terminal:
    fontFamily: "Spline Sans Mono, ui-monospace, SFMono-Regular, Menlo, monospace"
    fontSize: "15px"
    fontWeight: 400
    lineHeight: 1.85
rounded:
  xs: "6px"
  sm: "8px"
  md: "12px"
  lg: "14px"
  pill: "999px"
spacing:
  gutter: "clamp(20px, 4vw, 40px)"
  wrap: "1200px"
  group: "12px"
  field: "18px"
  card: "22px"
  column: "56px"
  section: "88px"
components:
  button-primary:
    backgroundColor: "{colors.primary}"
    textColor: "#ffffff"
    typography: "{typography.label}"
    rounded: "{rounded.sm}"
    padding: "0 18px"
    height: "44px"
  button-primary-hover:
    backgroundColor: "{colors.primary-deep}"
    textColor: "#ffffff"
  button-outline:
    backgroundColor: "transparent"
    textColor: "{colors.text}"
    rounded: "{rounded.sm}"
    padding: "0 18px"
    height: "44px"
  button-outline-hover:
    backgroundColor: "{colors.panel}"
    textColor: "{colors.text}"
  button-small:
    rounded: "{rounded.sm}"
    padding: "0 14px"
    height: "36px"
  input:
    backgroundColor: "{colors.navy-ground}"
    textColor: "{colors.text}"
    typography: "{typography.body}"
    rounded: "{rounded.sm}"
    padding: "11px 13px"
  panel-card:
    backgroundColor: "{colors.panel}"
    rounded: "{rounded.lg}"
    padding: "30px"
  setup-tab:
    textColor: "{colors.text-dim}"
    padding: "10px 12px 12px"
  setup-tab-selected:
    textColor: "{colors.text}"
  tag:
    textColor: "{colors.text}"
    rounded: "{rounded.pill}"
    padding: "2px 9px"
  nav-bar:
    backgroundColor: "{colors.navy-ground}"
    height: "68px"
---

# Design System: CHANGEME_BRAND

## Overview

**Creative North Star: "The Well-Kept Registry"**

This is the category standard for a hosted package service, worn on purpose: a deep navy ground, raised navy panels drawn with one-pixel hairlines, one saturated blue for the action that matters, and a grotesque sans that reads as competent rather than clever. The site should sit beside package-registry hosting sites as an equal and draw no second look. Nothing is conceptual; the craft lives in the alignment, the hairlines and the honesty of the numbers.

Density is moderate and documentary. Content runs inside a 1200px column; landing sections breathe at 88px, while docs, status and changelog tighten into ruled lists and tables. The only movement is functional: the setup card's ecosystem tabs swap command and output in place, and the region numbers refresh every five seconds by changing their text, never by animating.

The system rejects concept worlds, glow, gradients, and every trace of the main branch's seven-segment / LED look. No asset, palette value or typeface is shared with that variant.

**Key Characteristics:**
- Navy-on-navy tonal layering with 1px hairlines; one soft shadow, only under the hero setup card.
- A single primary blue for filled actions; a lighter link blue for inline links and URLs.
- Green, amber and red exist only to report state.
- Hanken Grotesk for everything readable, Spline Sans Mono for everything you would paste into a terminal.
- Gently rounded containers (8 to 14px); pills only for small state tags.

## Colors

A cool, low-chroma navy scale carries the whole surface; color beyond it is either the action blue or a status signal.

### Primary
- **Action Blue** (primary): filled buttons (Request access, sign-in submit), the selected setup-tab underline, the skip link, the favicon and wordmark tile, the input focus border.
- **Pressed Blue** (primary-deep): hover state of filled buttons only.
- **Link Blue** (link): inline links, URLs inside commands, the focus outline, the input caret, the "Fixed" changelog tag. **Pale Link Blue** (link-hover) is its hover.

### Neutral
- **Navy Ground** (navy-ground): page background, the sticky nav (at 95% opacity), form field fill.
- **Navy Band** (navy-band): alternating landing sections, one step above the ground.
- **Panel Navy** (panel): cards, the setup card, metrics strip, table header row, closing call-to-action, auth and contact panels, hover fill on outline buttons and docs links.
- **Raised Navy** (panel-raised): inline code chips and the current docs-nav item.
- **Hairline** (hairline): every divider, card border, table rule and section top border.
- **Strong Hairline** (hairline-strong): outline-button and input borders, the notice box border, neutral tags. **Hover Hairline** (hairline-hover) is their hover border.
- **Ink** (text), **Muted Ink** (text-muted), **Dim Ink** (text-dim): headings and primary copy; supporting copy and nav links; captions, timestamps, prompts, legends.

### Status
- **Ok Green** (state-ok), **Degraded Amber** (state-warn), **Down Red** (state-bad): status dots, uptime bars, incident impact pills, changelog Added/Changed tags, form success and error notices. Washes are the same hue at 7 to 10% fill with a 35 to 50% border.

### Named Rules
**The One Blue Rule.** The filled blue marks the primary action and nothing decorative. At most two filled blue buttons per viewport (nav plus one in-content).

**The State-Only Color Rule.** Green, amber and red appear only when they report a state. They are never section accents, illustrations or brand color.

## Typography

**Display Font:** Hanken Grotesk (variable, self-hosted; with system-ui fallback)
**Body Font:** Hanken Grotesk
**Label/Mono Font:** Spline Sans Mono (variable, self-hosted; with ui-monospace fallback)

**Character:** A neutral, slightly warm grotesque set tight at large sizes, paired with a plain mono that makes commands, paths and hostnames unmistakably copyable.

### Hierarchy
- **Display** (700, clamp 38 to 56px, 1.05, -0.03em): the landing hero headline only.
- **Page Title** (700, clamp 34 to 46px, -0.028em): the H1 of status, changelog and contact; the 404 runs slightly larger (up to 52px).
- **Headline** (700, clamp 28 to 38px, -0.025em): landing section heads; smaller clamps (24 to 34px) for the live-region and closing blocks; 25px inside prose.
- **Title** (700, 17 to 22px, -0.015em): card, step, incident and changelog entry heads.
- **Metric** (650, 30px, tabular figures): live region numbers; units drop to 15px muted.
- **Lead** (400, 18 to 20px, 1.5, muted): one-sentence subcopy under heroes and page titles.
- **Body** (400, 16px, 1.6): all running copy; prose is 16.5px/1.7 capped at 70ch.
- **Label** (600, 13.5 to 14px): form labels, table headers, footer column heads, docs-nav group heads. Sentence case, no tracking.
- **Code** (Spline Sans Mono, 13.5px, 1.75): code blocks, table cells holding paths or hosts, mirror paths in the ecosystem row.
- **Terminal** (Spline Sans Mono, 15px, 1.85): the hero setup card; drops to 12.5px with wrapping on phones.

### Named Rules
**The Paste Test Rule.** Anything a reader would type or paste (commands, URLs, paths, hostnames, tokens, versions) is mono; everything else is sans.

**The Tabular Numbers Rule.** Every number that updates or aligns in a column uses tabular figures.

## Layout

A centered 1200px column with a fluid gutter (20 to 40px). Landing sections stack at 88px vertical padding (64px on phones), each separated by a full-width hairline, alternating ground and band backgrounds. The hero is a two-column split: copy left, a setup card up to 568px right, 52px apart, collapsing to one column at 1080px.

Multi-item rows (ecosystems, metrics, request flow) are equal-width grids of four divided by internal hairlines rather than gaps; they fall to two columns at 1080 or 860px and to one at 620px. Docs use a 230px sticky sidebar plus a 70ch article; under 860px the sidebar becomes a wrapped inline list above the article. Status, changelog and incident timelines are ruled lists: a hairline top border per item, a fixed left column for date or time (170px / 120px), content right.

Breakpoints: 1080px, 860px (nav collapses to a menu button), 620px.

## Elevation & Depth

Depth is tonal: ground, band, panel and raised panel are successively lighter navies, and hairlines do the rest. Exactly one shadow exists, a soft drop under the hero setup card, lifting the product's working surface off the page. Focus uses a 3px blue halo on inputs and a 2px link-blue outline elsewhere.

### Shadow Vocabulary
- **Setup lift** (`box-shadow: 0 24px 48px -24px rgba(0, 0, 0, .65)`): the hero setup card only.

### Named Rules
**The Hairline Rule.** Separation comes from 1px borders and one-step tonal shifts, never from shadows, glows or gradients.

## Shapes

Gently rounded rectangles throughout: 14px for cards and grouped containers, 12px for tables, code blocks and notices, 8px for buttons, inputs and the menu button, 6px for small icon buttons and docs-nav highlights, 5px for inline code. Pills (999px) are reserved for small outlined tags (changelog type, incident impact). Status dots are circles; uptime bars are 2px-rounded slivers. Grouped items share one outer border with internal hairline dividers instead of being separate cards. Icons are 1.4 to 1.8px stroked line SVGs on a 16px grid, inheriting text color.

## Components

### Buttons
Plain, confident, one weight.
- **Shape:** gently rounded (8px), 44px tall, 600 weight 15px label, optional 16px trailing icon.
- **Primary:** Action Blue fill, white text, padding 0 18px.
- **Hover / Focus:** fill shifts to Pressed Blue over 150ms; keyboard focus shows the 2px link-blue outline offset 3px.
- **Outline:** transparent with a Strong Hairline border and Ink text; hover adds Panel fill and Hover Hairline border.
- **Small:** 36px tall, 14px label (nav Request access). Busy or disabled drops to 60% opacity.

### Tags
- **Style:** pill, 12px 600 text, 1px border, no fill. Neutral uses Strong Hairline; Added/Fixed/Changed and Minor/Major take the state hue for text and a 45 to 50% border.

### Cards / Containers
- **Corner Style:** 14px.
- **Background:** Panel Navy on the ground or band.
- **Shadow Strategy:** none, except the setup card (see Elevation & Depth).
- **Border:** 1px Hairline.
- **Internal Padding:** 22 to 34px; grouped grids use 20 to 28px cells split by hairlines.

### Inputs / Fields
- **Style:** Navy Ground fill, 1px Strong Hairline border, 8px radius, 16px text, padding 11px 13px; label above in Label style; optional hints in Dim Ink.
- **Focus:** border turns Action Blue with a 3px blue halo; caret is Link Blue.
- **Error:** border Down Red, message below in light red; form-level notices are tinted boxes in the state hue.

### Navigation
- **Style:** sticky 68px bar, 95% Navy Ground with a hairline bottom. Wordmark (blue tile mark plus 18px bold name) left; Docs, Status, Changelog, Contact in 15px Muted Ink; Sign in link and a small primary button right.
- **States:** hover and current page turn Ink; no underline, no pill.
- **Mobile:** under 860px a 40px outlined menu button opens a full-width stacked list with hairline separators, Sign in and Request access folded in.

### Setup Card (signature)
A Panel card with a tab bar (npm, pip, Go, Docker) and a copy button. Tabs are 14px sans in Dim Ink; the selected tab turns Ink with a 2px Action Blue underline. The body is Terminal type: Dim prompts, Ink commands, Link Blue URLs, italic pale variables, a green check on the final "served from the REGION cache" line. Tabs follow WAI-ARIA keyboard behavior (arrows, Home, End); switching swaps content in place with no transition.

### Status Strip
A grouped container per component: title, state label with dot, a 90-column uptime bar row (green, amber, red), and a dim caption row. An overall banner above uses the green wash.

## Do's and Don'ts

### Do:
- **Do** keep every surface on the navy scale and separate regions with 1px Hairline borders.
- **Do** reserve Action Blue (#2563eb) fill for primary actions and use Link Blue (#8db5ff) for inline links.
- **Do** set commands, paths, hosts and tokens in Spline Sans Mono, and numbers in tabular figures.
- **Do** group related items in one bordered container with internal dividers.
- **Do** update live numbers by replacing text, with no animation; honor reduced motion.

### Don't:
- **Don't** use gradients, glows, neon or LED/seven-segment effects, or anything from the main branch's look.
- **Don't** use green, amber or red for anything but state.
- **Don't** add shadows beyond the single setup-card lift.
- **Don't** load fonts, icons or scripts from outside the node.
