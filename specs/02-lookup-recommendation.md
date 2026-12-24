# 02 — Lookup + 3-Way Recommendation

**Status:** Accepted (2026-12-22, owner; built and tested — unchecked acceptance boxes below are still open)
**Amendment (2026-12-24, owner):** login wall: every page except login, OAuth and `/up` requires sign-in, and a signed-out visitor is redirected to `/login`. Lookup is signed-in only.
**Stack:** stock Laravel Go, server-rendered, PokeAPI via cached server client

## Goal

Old "battle" feature rebuilt: search PokeAPI by Pokemon name, show what it is strong/weak against, and recommend which of the player's current-game team has the best matchup — all three views: defense-first, offense-first, combined score. Type comparison only.

## Known facts

- Current flow: `pokemon/{name}` then parallel `type/{name}` fetches; `damage_relations` merged with dedupe + overlap resolution (`double ∩ half` → neutral and removed from both; `half ∩ noDamage` → immunity wins; `double ∩ noDamage` → immunity wins).
- Team is known server-side (name-only storage + cached PokeAPI fetch), so recommendations compute from the same type data without extra user input.
- Types are the most important field; extra payload fields are display-only and never enter the matchup math in v1.

## Scope

In scope:
- Search by name (trimmed, case-insensitive): result shows name, types, sprite, and Weak / Resistant / Immune blocks from merged damage relations; 404 → "Pokemon not found", other failures → plain user message.
- Recommendation panel on the lookup result, computed against the current-game team only: all three rankings side by side (or stacked on mobile), each listing the team mon with its 1-line reason (e.g. "resists X, weak to nothing from Y").
- Rules (v1, type-only):
  - Defense-first: fewest weaknesses vs opponent types, tie-break most resistances, then immunities.
  - Offense-first: most double-damage coverage vs opponent types.
  - Combined: offense score minus defense penalties in one number, ties broken toward defense.
- Server-side caching of PokeAPI pokemon + type responses; rate-limit errors surface as retry-later messages.

Out of scope: base stats, abilities, moves, STAB, speed tiers, or any non-type weighting; caching across games beyond the shared type cache; Inertia or client-side recomputation.

## Acceptance

- [ ] Search `pikachu` shows Electric + correct Weak/Resistant/Immune; unknown name shows "Pokemon not found".
- [ ] With a 3-mon current-game team, all three recommendation views render with the same opponent, each naming a winner with its reason.
- [ ] Empty current-game team → lookup still works; recommendation panel shows "add to your team to get picks".
- [ ] Opponent of another game has no effect — recommendations always use the current game's team.
- [ ] PokeAPI outage/rate limit → user message + no 500; cached repeat search avoids refetch.
- [x] Lookup is signed-in only: guest `GET /lookup` → 302 to `/login` (test: `TestGuestIsRedirectedToLogin`).

## Go test checks (`go test ./...`)

- Pure unit tests for overlap resolution + merge (identity, dedupe, each conflict rule, input not mutated) and for the three ranking functions on fixed fixtures (ties, dual-type opponent, immunity-wins cases).
- Feature tests for the lookup handler with a faked PokeAPI client: 200 + rendered blocks, 404 → not-found message, upstream 500/429 → user message, cache hit makes no second upstream call.
- Recommendation tests run the handlers against a seeded team (no live PokeAPI): each of the three views returns the expected winner + reason; version-scoping asserted (scarlet team used while on scarlet, red team ignored).
