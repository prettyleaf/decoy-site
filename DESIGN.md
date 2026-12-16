---
name: CHANGEME_BRAND
description: A regional telemetry ingest edge that presents itself as its own front panel.
colors:
  ground: "#0a0a0a"
  panel: "#0f0e0e"
  panel-2: "#141212"
  line: "#2a1714"
  line-2: "#452019"
  ghost: "#171211"
  ghost-on-panel: "#1d1716"
  red: "#ff3b30"
  red-soft: "#ff6a5f"
  red-deep: "#8f1d17"
  red-wash: "rgba(255, 59, 48, 0.08)"
  green: "#00e060"
  green-ghost: "#0f2216"
  amber: "#ffb400"
  text: "#e6e0d7"
  text-2: "#a9a197"
  text-3: "#8a8278"
typography:
  display:
    fontFamily: "DSEG14, ui-monospace, monospace"
    fontSize: "clamp(30px, 5.4vw, 84px)"
    fontWeight: 700
    lineHeight: 1
    letterSpacing: "0.04em"
  headline:
    fontFamily: "DSEG14, ui-monospace, monospace"
    fontSize: "clamp(22px, 2.5vw, 36px)"
    fontWeight: 700
    lineHeight: 1
    letterSpacing: "0.04em"
  numeral:
    fontFamily: "DSEG7, ui-monospace, monospace"
    fontSize: "clamp(56px, 6.2vw, 92px)"
    fontWeight: 700
    lineHeight: 1
    letterSpacing: "0.04em"
  title:
    fontFamily: "Barlow Semi Condensed, Arial Narrow, system-ui, sans-serif"
    fontSize: "28px"
    fontWeight: 600
    lineHeight: 1.2
  body:
    fontFamily: "Barlow Semi Condensed, Arial Narrow, system-ui, sans-serif"
    fontSize: "18px"
    fontWeight: 400
    lineHeight: 1.55
    fontFeature: "\"tnum\" 1, \"lnum\" 1"
  mono:
    fontFamily: "JetBrains Mono, ui-monospace, SFMono-Regular, Menlo, Consolas, monospace"
    fontSize: "15px"
    fontWeight: 400
    lineHeight: 1.4
    fontFeature: "\"tnum\" 1, \"zero\" 1"
  control:
    fontFamily: "JetBrains Mono, ui-monospace, SFMono-Regular, Menlo, Consolas, monospace"
    fontSize: "13px"
    fontWeight: 600
    lineHeight: 1
    letterSpacing: "0.14em"
  label:
    fontFamily: "JetBrains Mono, ui-monospace, SFMono-Regular, Menlo, Consolas, monospace"
    fontSize: "11.5px"
    fontWeight: 600
    lineHeight: 1.3
    letterSpacing: "0.14em"
rounded:
  tag: "2px"
  inset: "3px"
  cell: "4px"
spacing:
  gap: "clamp(16px, 2vw, 28px)"
  pad: "clamp(20px, 4vw, 56px)"
  column-gap: "clamp(28px, 4vw, 64px)"
  section: "clamp(56px, 8vw, 104px)"
components:
  button-lit:
    backgroundColor: "{colors.red}"
    textColor: "{colors.ground}"
    typography: "{typography.control}"
    rounded: "{rounded.cell}"
    padding: "0 22px"
    height: "48px"
  button-lit-hover:
    backgroundColor: "{colors.red-soft}"
    textColor: "{colors.ground}"
  button-line:
    backgroundColor: "transparent"
    textColor: "{colors.text}"
    typography: "{typography.control}"
    rounded: "{rounded.cell}"
    padding: "0 22px"
    height: "48px"
  button-line-hover:
    textColor: "{colors.red-soft}"
  panel:
    backgroundColor: "{colors.panel}"
    rounded: "{rounded.cell}"
    padding: "22px 24px 18px"
  readout-inset:
    backgroundColor: "{colors.panel-2}"
    rounded: "{rounded.inset}"
    padding: "14px 16px"
  input:
    backgroundColor: "#070707"
    textColor: "{colors.text}"
    typography: "{typography.mono}"
    rounded: "{rounded.inset}"
    padding: "12px 14px"
    height: "48px"
  nav-link:
    textColor: "{colors.text-2}"
    typography: "{typography.control}"
    padding: "6px 0"
  nav-link-active:
    textColor: "{colors.red}"
  label:
    textColor: "{colors.red-soft}"
    typography: "{typography.label}"
  tag-now:
    textColor: "{colors.red}"
    rounded: "{rounded.tag}"
    padding: "2px 6px"
---

# Design System: CHANGEME_BRAND

## Overview

**Creative North Star: "The Front Panel"**

The site is the edge's own instrument face. A matte black chassis carries hairline dark-red cell borders, and every number and headline is set in a segment alphabet that is lit in LED red against the faint unlit segments behind it. Nothing on the page pretends to be a marketing page: the hero is a readout, the sections are labelled cells, the table is a ledger of digits. Density is that of a rack panel, quiet and evenly spaced, with the light coming from the type itself rather than from surfaces.

Three voices share the work. Segment faces (DSEG14 for words, DSEG7 for digits) are the display. JetBrains Mono, uppercase and tracked, labels cells, sets controls, the hero line, code and tabular numbers. Barlow Semi Condensed carries reading prose, because mono at reading length is costume, not information. Colour is almost entirely red on black; green and amber appear only when a component reports its state.

Motion is the motion of a display, not of a web page: values swap in place once a second, errors blink like an unset clock, nothing slides or fades in.

**Key Characteristics:**
- Matte black ground with 1px dark-red hairline cells and small 2-4px corners.
- Segment display type with ghost cells behind every lit character.
- LED red as the single lit voice; green and amber reserved for state.
- Mono uppercase labels and controls; condensed sans for prose.
- Depth from emitted light (text glow), not from raised surfaces.
- Instant swaps and stepped blinks; no tweened motion.

## Colors

A near-monochrome black chassis lit by one red, with two scoreboard state colours held in reserve.

### Primary
- **LED Red** (red): the lit voice. Lit segments, the filled primary button, the current nav item, the current table row, focus outlines, caret and selection.
- **Soft LED Red** (red-soft): readable red for labels, link hover and the lit button's hover; the red used for small text.
- **Unlit Filament Red** (red-deep): link underlines, list markers, error-form borders. Not a text colour.
- **Red Wash** (red-wash): the faint fill behind the current row, the active docs link and refused-form status.

### Secondary
- **Scoreboard Green** (green): healthy state only: OK readouts, operational status, the latest uptime dot, success messages and the response label of a 202. Its unlit cells use **Green Ghost** (green-ghost).

### Tertiary
- **Signal Amber** (amber): degraded state only: minor incidents, uptime below threshold, minor history dots.

### Neutral
- **Matte Ground** (ground): page background, and the dark text on filled red.
- **Panel Black** (panel): cells, code blocks, table heads, notes.
- **Inset Black** (panel-2): readouts inside a panel, inline code, the response block.
- **Hairline** (line): default 1px cell and row border, section dividers.
- **Hairline Lit** (line-2): control borders, emphasised panels, dashed note dividers, scrollbar thumb.
- **Ghost Segment** (ghost) / **Ghost on Panel** (ghost-on-panel): the unlit segment layer on ground and inside panels.
- **Warm Paper** (text), **Dim Paper** (text-2), **Faint Paper** (text-3): primary text, secondary prose and captions, dim labels and placeholders. All three meet AA on ground.

### Named Rules
**The Lit Voice Rule.** Red is the only colour that means "on, current, or act here". It is never used as a decorative tint on a surface larger than a button.

**The State-Only Rule.** Green means healthy and amber means degraded. Neither appears without a state behind it, and severity is also carried by weight and size, never by colour alone.

## Typography

**Display Font:** DSEG14 Classic Bold for words, DSEG7 Classic Bold for digits (fallback ui-monospace)
**Body Font:** Barlow Semi Condensed 400/500/600 (fallback Arial Narrow, system-ui)
**Label/Mono Font:** JetBrains Mono 400/600 (fallback ui-monospace, Menlo, Consolas)

**Character:** A segment display headlining over a terminal's labels, with a narrow, calm sans doing the reading. All fonts are self-hosted; segment faces load with `font-display: block` so ghost and lit layers never fall back mid-render.

### Hierarchy
- **Display** (DSEG14 700, clamp 30-84px, line-height 1): hero and closing headline lines, page titles (34-56px), status headline (36-88px), error code (56-120px).
- **Headline** (DSEG14 700, clamp 22-36px): section headings on home, status and error pages.
- **Numeral** (DSEG7 700, 22-92px): every live or tabular number, release versions, step numbers, code annotation numbers.
- **Title** (Barlow 600, 28px/1.2 in prose; clamp 26-34px for sans section headings; 20-24px for incident and step titles): headings inside reading content.
- **Body** (Barlow 400, 18px/1.55, 17px under 620px; lede 21px): prose, panel paragraphs, definitions; measure capped at 70ch in docs and legal, 30-46em elsewhere.
- **Mono** (JetBrains Mono 400, 15-17px): the hero line, code (14.5px/1.75), tables with tabular, slashed-zero figures, form inputs, docs nav.
- **Control** (JetBrains Mono 600, 12.5-13px, 0.14em, uppercase): buttons, nav, the sign-in cell.
- **Label** (JetBrains Mono 600, 10.5-12px, 0.12-0.14em, uppercase): cell titles, data captions, field labels, definition terms, timestamps.

### Named Rules
**The Prose Steps Aside Rule.** Labels, controls, code and numbers are mono or segment; anything read as sentences at length is Barlow. Docs-prose h2s stay in Barlow too.

**The Caption, Not Kicker Rule.** A label names the datum, field or cell it sits on. It is never placed as an eyebrow above a headline.

## Layout

Full-bleed sections inset by a fluid page pad (clamp 20-56px), separated by hairline rules and a fluid section rhythm (clamp 56-104px). Two-column splits use fractional grids: hero 7fr/5fr, intro-plus-content 4fr/8fr, contact 5fr/7fr, with a fluid column gap (clamp 28-64px). Docs use a fixed 240px sticky nav beside a 70ch article; changelog uses a 240px meta column. Definition lists and status rows are flat ruled lists (1px bottom borders), not cards.

The header is a sticky bar, 94% opaque ground with a bottom hairline. Breakpoints: 1080px collapses the two-column splits; 860px turns nav into a toggled vertical list, unsticks docs nav into a two-column grid, stacks the footer; 620px stacks paired readouts and form rows, sizes the hero headline to the viewport width, and lets action buttons fill the row.

## Elevation & Depth

Flat. Panels sit on the ground with a 1px border and a one-step darker or lighter fill, never a drop shadow. Depth comes from emitted light: lit segments carry a small red text glow, and their ghost cells sit in the same grid cell behind them. The only box shadows are the filled button's small dark lift and the 3px red focus halo on inputs.

### Shadow Vocabulary
- **Segment glow** (`text-shadow: 0 0 0.18em rgba(255, 59, 48, 0.45), 0 0 0.04em rgba(255, 110, 96, 0.6)`): every lit red segment; green and amber states use the same 0.18em glow in their own hue.
- **Brandmark glow** (`text-shadow: 0 0 0.25em rgba(255, 59, 48, 0.35)`): the segment wordmark, which shows no ghost cells.
- **Lit button lift** (`box-shadow: 0 2px 6px rgba(0, 0, 0, 0.5)`, hover `0 4px 12px rgba(0, 0, 0, 0.6)`): filled red buttons only.
- **Input focus halo** (`box-shadow: 0 0 0 3px rgba(255, 59, 48, 0.18)`): focused fields.

### Named Rules
**The Light Source Rule.** Light comes from lit characters, not from surfaces. Panels never glow and never float.

## Shapes

Hairline cells with barely-softened corners: 4px for cells, buttons and panels, 3px for insets, inputs and code chips, 2px for tags. Borders are 1px; dashed hairlines divide annotation notes from code and updates within an incident. Status history is a row of 90 thin cells drawn as dots, a radial gradient per cell. Icons are inline SVG at 14px, square line caps, 1.5px strokes.

**The Hairline Cell Rule.** Every container is a 1px dark-red outlined cell with a 2-4px corner. No pills, no large radii, no borderless floating cards.

## Components

### Buttons
Bordered display cells, uppercase and tracked.
- **Shape:** 4px corners, 48px tall, 22px side padding, 12px gap to an optional 14px SVG play or arrow glyph.
- **Lit (primary):** red fill, ground-coloured text, red border, small dark lift. Hover moves to soft red with a deeper lift.
- **Line (secondary):** transparent fill, warm paper text, hairline-lit border. Hover turns the text soft red and the border red.
- **Plain variant:** the line button in sentence case at 14px, used for an email address.
- **Active / busy:** pressed buttons drop 1px; disabled or busy buttons sit at 60% opacity with a progress cursor.
- **Transitions:** 160ms on colour, border and shadow, easing `cubic-bezier(0.16, 1, 0.3, 1)`.

### Cards / Containers
- **Corner Style:** 4px (insets 3px).
- **Background:** panel black; readouts inside use inset black.
- **Shadow Strategy:** none (see Elevation & Depth).
- **Border:** 1px hairline; emphasised panels (closing call, major incident) use hairline lit.
- **Internal Padding:** 22-24px for readout panels, clamp 22-56px for form and closing panels; a panel head row with a bottom hairline holds the label and a dim secondary label.

### Inputs / Fields
- **Style:** near-black well, 1px hairline-lit border, 3px corners, 48px tall, mono 16px text (textarea in Barlow 17px). Labels sit above in the label style; "Optional" in faint sentence case.
- **Hover / Focus:** border warms on hover; focus turns it red with a 3px red halo.
- **Error:** red border and a soft red message beneath. A refused form's status cell blinks twice in red on a red wash.

### Navigation
- **Top bar:** segment wordmark, a dim edge label behind a hairline divider, mono uppercase links in dim paper. Hover brightens to warm paper; the current page is red with a 1px red underline. The sign-in action is a 38px line button. Under 860px a 44px bordered menu button toggles a vertical list of ruled rows.
- **Docs nav:** mono 15px links with a left hairline; the current page gets a red left rule, red text and a red wash.

### Segment Readout (signature)
Each value is two stacked layers in one grid cell: ghost cells (all segments of the fixed cell count) behind, lit characters in front, padded to the cell count so the readout keeps its width. An accessible text copy sits alongside. Live readouts swap their layers once a second. In tables, rows other than the current one set lit digits in warm paper without glow.

### Data Table
Mono 15px, tabular slashed-zero figures, numbers right-aligned as segment numerals with a mono unit suffix; uppercase label-style header on panel black; the current row in red on a red wash with a bordered "now" tag.

### Annotated Code
A panel with a label-and-copy head, numbered lines, a dashed-ruled two-column list of notes keyed by red segment numerals, and a response block on inset black labelled in green.

## Do's and Don'ts

### Do:
- **Do** render every number and display headline through the segment helper with an explicit cell count, so ghost cells sit behind it.
- **Do** keep red as the single lit voice and use green (#00e060) and amber (#ffb400) only for reported state.
- **Do** caption data, fields and cells with the mono uppercase label (11.5px, 0.14em tracking).
- **Do** set reading prose in Barlow Semi Condensed at 18px/1.55 within 70ch.
- **Do** build containers as 1px hairline cells with 2-4px corners on panel black.
- **Do** change values by instant swap and signal errors with a stepped blink; show static values under reduced motion.

### Don't:
- **Don't** tween, slide or fade numbers; segment displays switch, they do not move.
- **Don't** put glow, gradients or drop shadows on panels; light belongs to lit characters.
- **Don't** use green or amber decoratively, or signal severity with colour alone.
- **Don't** set long prose in mono or in a segment face.
- **Don't** place a label as an eyebrow above a headline.
- **Don't** use the filament red (#8f1d17) for text that has to be read.
