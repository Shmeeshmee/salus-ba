# UI, copy and languages

Open this when you are about to change a screen in `web/`, `mobile/` or `landing/`, add copy, or add a language. Moved from CLAUDE.md ("UI direction", "Copy", "Languages"), 2026-12-05.

## UI direction

Decided by the owner for `web/` (and, in spirit, `mobile/`). A screen that follows these rules looks like Salus and
not like every other dashboard; when a choice is open, usability and function come before looks.

- Light, clean dashboard look with mint/green accents. Flat page backgrounds; a gradient appears only as an accent on
  the current-appointment card, never behind a page.
- Show only what the practitioner needs right now; the rest sits behind a tooltip or a dropdown. An empty margin beats
  a third column of numbers.
- A Helvetica-like sans-serif, bundled from npm like the landing page's fonts (no third-party requests).
- Few icons, custom SVG, one consistent stroke; no icon packs sprinkled across the UI.
- Animations are restrained and purposeful: a transition that explains what moved, never decoration. Respect
  `prefers-reduced-motion`.
- The questionnaire builder is drag-and-drop and must stay simple to look at while doing a lot (sections, conditional
  questions, file and video uploads); complexity goes into the data model and tests, not onto the screen.

## Copy

Plain and professional: no hype, no exclamation marks, no emoji. Sentence case for headings and buttons.
Medical wording in demo or placeholder content stays labelled as a placeholder, and nothing in the product
presents itself as a diagnosis unless a practitioner made it.

## Languages

Salus speaks ten languages, BCP 47 tags of the Postgres enum `language`: staff (`web/`) use `bs`, `hr`,
`sr-Latn`, `sr-Cyrl`, `en`; patients (`mobile/`, e-mails) those and `de`, `ar`, `tr`, `it`, `fr`. Serbian is
ijekavian in both scripts; Bosnian and Croatian follow their own standards. `docs/i18n/` has the rest (SPEC,
`TRANSLATIONS.md`).

- No hard-coded user-facing string: every one goes through the catalog (`web/src/i18n/<area>/<language>.json`,
  `mobile/lib/l10n/app_<language>.arb`, `internal/notification/templates/<language>/`). The API returns codes,
  never sentences.
- A string added or changed is written in every language of its app in the same commit (web: the five staff
  languages; mobile and e-mail: all ten), as ICU MessageFormat, never joined from pieces. `make i18n-check`
  (inside `make web-lint`, `make mobile-analyze` and `make lint`) fails on a missing or extra key, a placeholder
  or plural mismatch, or invalid ICU.
- Strings with legal weight (consent, privacy notice links, permission prompts, cancellation and revocation
  effects) carry the `legal` tag: `"description": "legal"` in the web JSON, `@` metadata in the ARB.
- The language picker shows each language by its own name (endonym). Dates, times and numbers go through
  `Intl` / `intl` in the UI language: 24-hour times and Latin digits everywhere, Arabic included.
- Adding a language is a forward migration (`ALTER TYPE language ADD VALUE`) plus its catalogs.
