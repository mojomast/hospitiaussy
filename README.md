# Hospitia

Hospitia is a Go CLI that turns overnight houseguest hosting into a compact service blueprint. It helps ordinary hosts make frontstage expectations, backstage labor, physical evidence, failure points, and recovery needs visible before warmth turns into resentment.

## Why it exists

A spare room is not a hotel room, but it still has touchpoints: arrival, keys, towels, food, bathroom timing, quiet hours, pets, remote-work calls, private time, departure, and cleanup. Hospitia uses service-blueprinting concepts to produce a host-facing plan and a filtered guest-facing card that shares useful logistics without exposing private stress notes.

## Install

```bash
go install github.com/mojomast/hospitiaussy@latest
```

Or from a checkout:

```bash
go build -o hospitia .
```

## Usage

Generate starter JSON:

```bash
hospitia sample --output cousin.json
```

Create a Markdown hosting blueprint:

```bash
hospitia plan --input cousin.json --format markdown --output HOSPITIA-CARD.md
```

Run the built-in cousin-in-a-one-bath-apartment demo:

```bash
hospitia demo
```

Supported output formats are `text`, `markdown`, and `json`.

## What the report includes

- Touchpoint blueprint with guest action, frontstage host action, backstage prep, evidence, dependency, failure mode, and energy cost.
- Boundary scripts for work windows, food labor, pets/allergies, quiet hours, and non-negotiables.
- Self-serve artifacts such as towel baskets, breakfast shelves, transit cards, and key notes.
- Failure warnings for shared-bathroom bottlenecks, hidden food labor, unclear departures, pet/allergy conflicts, and host recovery gaps.
- A guest-facing card that filters out private host notes.

## Tests

```bash
go test ./...
```

## Privacy and ethics

Hospitia is offline, deterministic, and does not scrape contacts, import calendars, score guests, or generate manipulative persuasion. It treats “no overnight hosting,” “shorter visit,” and self-serve boundaries as valid hospitality-preserving choices.
