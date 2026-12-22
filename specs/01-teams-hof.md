# 01 — Teams + Hall of Fame

**Status:** Accepted (2026-12-22, owner; built and tested — unchecked acceptance boxes below are still open)
**Stack:** stock Laravel Go, server-rendered `resources/views`, Postgres, `go test ./...`

## Goal

One game at a time: save the 6-Pokemon team for the game being played, review it mid-playthrough, enshrine it in the Hall of Fame after beating the game.

## Known facts

- Current app: one active roster per `(user, version)` where version is a PokeAPI version slug (`red`, `scarlet`, …), validated against a static allowlist; max 6 per team, unique name per team; enshrine flips `active` → `enshrined` with `enshrined_at/title/notes` and starts a fresh empty active team; unlimited memorials per `(user, version)`.
- Team storage for the rewrite: name-only + live PokeAPI fetch with cache (decision 11 in `../project.md`); team view filters to the current game; types are the most important field; UI starts from the full PokeAPI pokemon payload then pares down.
- PokeAPI today contributes name, types, sprites, and merged damage relations; full payload also has abilities, base stats, height/weight, moves.

## Scope

In scope:
- Team CRUD per game: list current-game team, add by Pokemon name (live PokeAPI lookup + cache), remove, 0–6 active, duplicate-name guard.
- Version/game scoping: version slug validated against allowlist; switching games shows that game's team only.
- Enshrine flow: 1–6 mons required; optional title/notes; memorial is read-only; delete memorial only.
- Mid-playthrough review page: for each mon show at minimum name, types, effectiveness (weak/resistant/immune), sprite; extra PokeAPI fields only if they survive the pare-down pass.

Out of scope: nicknames, battle stats beyond PokeAPI passthrough, version-legality checks, public sharing, Inertia, additional games UI.

## Acceptance

- [ ] Fresh user on `scarlet` sees an empty team; adding ≤6 works; switching to `red` shows a separate empty team.
- [ ] Enshrine with 0 mons fails with a user message; with 1–6 the memorial appears in the Hall of Fame newest-first and the active team resets to empty.
- [ ] Memorials have no add/remove controls; deleting a memorial leaves the active team intact.
- [ ] Missing/invalid version fails with a user message, not a 500.
- [ ] Guests redirect to login; users only ever see their own teams (foreign id reads as not-found).

## Go test checks (`go test ./...`)

- Feature tests with `tests.New(t)` / HTTP client (`client.Get`, `client.Post`, etc.): active-team isolation per version, 6-max + duplicate guards, enshrine empty → 400 + message, enshrine 2 mons → memorial row + fresh active, HOF list newest-first + scoped by version, delete own enshrined cascades members, other user's id → 404, own active id via HOF delete → 404.
- Rule unit tests for `canAddPokemon` / `canEnshrine` (pure, DB-free).
- Auth wiring asserted once per family (401 logged-out); no live PokeAPI or real DB in unit scope — fake the PokeAPI client and use the repo's Postgres/PGlite-equivalent harness.
