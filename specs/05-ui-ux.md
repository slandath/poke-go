# 05 — UI/UX Design

**Status:** Accepted (2026-12-20)
**Amendment (2026-12-21):** npm/Vite removed entirely — Bootstrap 5.3.9 + Icons 1.13.2 are vendored under `public/vendor/`, app CSS lives at `public/css/app.css`, toggler/tooltip JS at `public/js/main.js`, all linked with plain tags (no build step, Go-only toolchain).
**Amendment (2026-12-22):** game versions display as proper game names (decision 10); slugs stay in URLs, forms, and storage.
**Amendment (2026-12-24, owner):** login wall (spec 04). The signed-out drawer shows only **Log in**, because signed-out visitors only ever see `/login`. The welcome page is gone: `/` sends a signed-in user to Teams, and a guest to `/login`.
**Amendment (2026-12-22, owner; written into this spec 2026-12-24):** icon-only action buttons (decision 11). The Add, Remove, Enshrine team, Look up, and Delete memorial buttons drop their visible text. The login, welcome, and guide link-buttons and the theme menu keep their text.
**Stack:** stock Bootstrap 5.3 + Bootstrap Icons, wired like mtgPrice; server-rendered Go templates, checked-in views
**Supersedes:** nothing — first visual design spec; the four feature specs' behavior and acceptance are unchanged

## Goal

Give poke-go a deliberate visual design so it reads as a finished companion tool, not scaffolding: one Bootstrap layout across every page, stock Bootstrap look in dark or light mode, and guides that no longer look like a separate app.

## Known facts

- Stack: server-rendered Go templates; single stylesheet `resources/css/app.css` (currently `@import 'tailwindcss'` for base/reset plus ~340 lines of hand-written guide and recommendation CSS). No component library, no Bootstrap dependency in poke-go yet.
- No Tailwind utility classes are used in any template; only the guide/recommendation custom classes.
- Styled today: guides (sidebar, tables, code blocks, pagination, action buttons), recommendations grid (3-column on desktop, stacked on mobile).
- Unstyled: layout nav (bare links + logout form), welcome, login (two bare links), teams roster + forms, Hall of Fame list, lookup result + matchup blocks, status/error messages (bare `<p>`).
- Guide CSS hard-codes light-mode colors (`#fff`, `#f3f4f6`, `#111827`, `#1d4ed8` links, `#d1d5db`/`#e5e7eb` borders, `#eff6ff` blockquote) and is unreadable or broken on a dark background.
- Sprites today: 96px in lookup, 72px in roster (`<img>` from stored sprite URLs).
- Hall of Fame (`/hall-of-fame`) is signed-in only and currently not linked from the nav or any other page.
- Reference: mtgPrice uses Bootstrap (`bootstrap` 5.3.9 + `bootstrap-icons` 1.13.2; `app.css` imports both, `resources/js/main.js` imports `bootstrap/dist/js/bootstrap.bundle.min.js`; layout loads `{{vite "resources/css/app.css" "resources/js/main.js"}}`).
- Bootstrap 5.3 status for the color-mode toggle (verified against Bootstrap v5.3.9 docs and repo): Bootstrap ships **no built-in toggle component**. The color-modes docs page says "Bootstrap does not yet ship with a built-in color mode picker, but you can use the one from our own documentation if you like" and documents the docs' own toggler: `color-modes.js` (localStorage `theme`, sets `data-bs-theme` on `<html>`, Light/Dark/Auto, Auto follows `prefers-color-scheme`, listens for system changes, updates `aria-pressed`/active state) plus the `ThemeToggler` dropdown markup (`#bd-theme` button + `[data-bs-theme-value]` items) and a small CSS rule showing the check icon on the active item.
- Constraints from earlier decisions: server-rendered by default; mobile (~390px) must work; no Inertia.

## Decisions (locked)

1. **Design language: Bootstrap like mtgPrice** — `bootstrap` + `bootstrap-icons` npm deps, CSS `@import` in `app.css`, theme overrides (if any) via `--bs-*` variables.
2. **Stock Bootstrap palette to start** — Bootstrap's default theme (default primary blue, default components); no custom `--bs-*` brand overrides in this pass. A poke-go palette is a later option after seeing the stock look.
3. **Dark mode via Bootstrap's documented toggler** — follow the documentation's solution (not hand-rolled):
   - `color-modes.js` logic from the Bootstrap docs, faithful: same `localStorage` key `theme`, Light / Dark / Auto options, `data-bs-theme` on `<html>`, Auto follows `prefers-color-scheme` and reacts to system changes, `aria-pressed` + active item state.
   - **Starts in Auto** when no choice is stored, so first load follows the OS color scheme (owner confirmed: the documentation's recommendation).
   - Markup follows the docs' `ThemeToggler` dropdown (`#bd-theme` button with `data-bs-toggle="dropdown"` and Light / Dark / Auto `[data-bs-theme-value]` items with icons and a check on the active item), placed on the left side of the navbar immediately to the right of the **Poke-go** brand. The hamburger toggler stays on the right.
   - Icons use the `bootstrap-icons` font (`bi-circle-half`, `bi-sun-fill`, `bi-moon-stars-fill`, `bi-check2`) instead of the docs' inline SVG sprite; only the icon-swap line in the script is adjusted. Everything else stays faithful to the docs script.
   - Script loads at the top of the document so the stored/system theme applies before paint (no flash).
4. **Navigation = mtgPrice's structure, all links inside the off-canvas drawer** — `navbar` with brand **Poke-go** on the left, the theme toggle immediately to its right, and the hamburger toggler on the far right, at every viewport (mtgPrice's `#navDrawer` is an `offcanvas-end` drawer at all breakpoints, so it is the only nav on desktop too). Drawer contains:
   - Signed in: **Teams**, **Lookup**, **Guides**, **Hall of Fame** (new top-level link — currently unreachable from the UI), then Log out as an icon-only button with an accessible name and tooltip.
   - Signed out: **Log in** only (amendment 2026-12-24).
   - Uses Bootstrap's offcanvas JS bundle (`bootstrap.bundle.min.js`), not hand-rolled toggling.
   - Current page link marked with `aria-current="page"`; Bootstrap's stock navbar/drawer colors for the active color mode (no custom navbar colors in this pass).
5. **Guides: tokenize + light componentization** — keep the guide layout (sidebar, content column, tables); replace every hard-coded color in guide CSS with Bootstrap CSS variables (`--bs-body-color`, `--bs-border-color`, `--bs-tertiary-bg`, `--bs-link-color`, …) so guides follow light/dark automatically. Guide action buttons become Bootstrap `btn` classes; prev/next becomes a Bootstrap `pagination`. Markdown tables stay styled by `.guide-content table` rules, now using variables.
6. **Type badges: per-type colors** — Bootstrap `.badge` plus a `.type-*` modifier per Pokémon type, using the standard 18-type color language with text contrast tuned for both light and dark mode. Used in the lookup result, team roster, and recommendations.
7. **Sprites + roster: card presentation** —
   - Lookup: a "Pokédex entry" card — larger sprite (~128px) on a subtle tile, name, type badges, then Weak / Resistant / Immune sections.
   - Team roster: responsive grid of cards, one per Pokémon — small sprite (~72px), name, type badges, a "Match-ups" expander (Bootstrap collapse or styled `<details>`), and a Remove button.
8. **Scope: all pages in one pass** — layout + navbar + theme toggle, welcome, login, teams, Hall of Fame, lookup, and the guide dark-mode conversion together.
9. **Button standard: icons, accessible names, tooltips** — buttons use Bootstrap Icons instead of visible text (the logout button is icon-only: `bi-box-arrow-right`). Every button must have an accessible name: icon-only buttons carry an `aria-label` naming the action, decorative icons are `aria-hidden="true"`, semantics are native `<button>`/`<a>` with the right `type`, focus stays visible, and all screen-reader best practices apply. Every icon-only button must also show a tooltip pop-up on hover and focus that says what the button does; the tooltip text matches the button's accessible name (e.g. logout: `aria-label="Log out"` + tooltip "Log out"). Tooltips use Bootstrap's Tooltip plugin (`data-bs-title`, initialized in `main.js`), never hand-rolled JavaScript. Icon-only navbar controls (theme toggle, hamburger, drawer close) and the logout button follow this standard; text-labeled buttons still present on older views are converted as those views are touched.
10. **Game names, not slugs, in visible text** — wherever a game version is shown to the user (version selects on Teams, Lookup, and Hall of Fame; page headings; empty-team text; the recommendation line; memorial cards), it renders as the official game name (`firered` → "FireRed", `lets-go-pikachu` → "Let's Go, Pikachu!", `the-teal-mask-scarlet` → "The Teal Mask (Scarlet)"). Labels live in one map beside the version allowlist in `support/pokeapi/versions.go`, exposed to templates as `{{gameVersion .}}`; an unknown slug renders as the slug itself. Display only: `<option value>`, `?version=` URLs, form posts, validation, and stored rows keep the PokeAPI slug unchanged.
11. **Icon-only action buttons (amendment 2026-12-22, owner)** — the five action buttons become icon-only under decision 9's standard: Add (Teams add form, `bi-plus-lg`), Remove (roster card, `bi-trash`), Enshrine team (Teams, `bi-trophy`), Look up (Lookup form, `bi-search`), and Delete memorial (Hall of Fame, `bi-trash`). Each keeps its current icon, type, and Bootstrap colour and size classes; only the visible text goes. Each gets an `aria-label` and a Bootstrap tooltip (`data-bs-toggle="tooltip"`, `data-bs-title`) carrying the action's current text ("Add", "Remove", "Enshrine team", "Look up", "Delete memorial"), and the icon stays `aria-hidden="true"`. The login buttons (Continue with GitHub / Discord), the guide page link-buttons, and the theme menu's Light / Dark / Auto items keep their visible text. (The welcome page named in the owner's decision was removed by the login wall.) No route, handler, form field, or behaviour changes.

## Scope

In scope:
- Bootstrap + Bootstrap Icons wiring in `package.json`, `resources/css/app.css`. `@import 'tailwindcss'` is dropped (no template uses Tailwind utilities; Bootstrap's reboot replaces its preflight).
- `resources/js/main.js` (currently empty) imports `bootstrap/dist/js/bootstrap.bundle.min.js`, initializes Bootstrap tooltips for icon-only controls, and includes the docs' color-mode toggler; `layout.html` loads `{{vite "resources/css/app.css" "resources/js/main.js"}}`.
- New `layout.html`: navbar + offcanvas drawer + theme toggle, flash/status as Bootstrap dismissible alerts, content in a Bootstrap container with sensible spacing and footer-less page structure as today.
- Restyle of every view: welcome, login (GitHub/Discord actions as Bootstrap buttons), lookup (search form, result card, matchup blocks, recommendations as cards in the existing 3-column/stacked grid), teams (version select, add form, roster card grid, enshrine form), Hall of Fame (version filter, memorial cards, delete button with confirm), error/status messages.
- Guide views: action buttons → `.btn`, prev/next → Bootstrap pagination; guide CSS colors → Bootstrap CSS variables; dark-mode readable markdown (tables, code, blockquotes).
- Per-type badge palette (18 types) as the only new visual asset, plus minimal CSS needed for the docs toggler's active check icon.
- Game-name labels for every allowlisted version slug and a `gameVersion` template function (decision 10).

Out of scope:
- Custom brand palette, custom `--bs-*` overrides, custom fonts, logos/artwork, Pokedex animation, extra JS interactivity beyond Bootstrap's bundle (including its Tooltip plugin), the docs toggler, and their initialization.
- Changing any routes, handlers, data, validation, auth behavior, or feature flags. The four feature specs' acceptance stays as-is.
- SPA/Inertia, client-side rendering, Tailwind utility adoption.
- New pages or features (e.g. a public Hall of Fame, search, profile page).

## Acceptance

- [x] Every page renders inside the Bootstrap layout: navbar with brand **Poke-go**, theme toggle, hamburger opening the off-canvas drawer with the correct links for signed-in vs. signed-out state; Hall of Fame appears in the drawer when signed in; the current page is marked `aria-current="page"`.
- [x] Theme toggle works as in Bootstrap's docs: Light / Dark / Auto options; choice persists across reloads (`localStorage` key `theme`); Auto follows the OS preference and reacts when the OS changes; first visit with no stored choice follows the OS; no light flash before paint.
- [x] Stock Bootstrap look in both modes: no custom brand overrides; components (buttons, forms, cards, alerts, badges, offcanvas, dropdown) are default Bootstrap; dark mode is legible everywhere.
- [x] Mobile (~390px) and desktop: nav drawer opens and closes; no horizontal overflow on any page, including guide pages with wide tables.
- [x] Guides render correctly in both themes — tables, code blocks, blockquotes, sidebar, action buttons, prev/next pagination — with all 24 FireRed pages still returning 200.
- [x] Lookup result shows the Pokédex card (sprite on a tile, name, type badges, Weak / Resistant / Immune) and recommendations render as readable cards; team roster renders as a card grid with expandable match-ups and working Remove; enshrine form and Hall of Fame render as Bootstrap forms/cards and still work end to end.
- [x] Type badges are color-coded for all 18 types and readable in both modes on lookup, roster, and recommendations.
- [x] Status and error messages render as Bootstrap alerts with accessible roles (`role="status"` / `role="alert"`).
- [x] `go test ./...` passes; `go build ./...` succeeds (amended 2026-12-22 by spec 06 for the Go-only toolchain); production container still serves pages (Railway deploy verified or local container smoke test).
- [x] Theme toggle sits on the left side of the navbar immediately to the right of the **Poke-go** brand on every viewport; the hamburger stays on the right.
- [x] Logout is an icon-only button (`bi-box-arrow-right`) with `aria-label="Log out"` and a Bootstrap tooltip reading "Log out" on hover/focus; icon-only navbar controls (theme toggle, hamburger, drawer close) have accessible names and matching tooltips.
- [x] Teams, Lookup, and Hall of Fame show game names (e.g. "FireRed") in version selects, headings, and body text, while option values, URLs, and saved data still use the slug (e.g. `firered`).
- [ ] The Add, Remove, Enshrine team, Look up, and Delete memorial buttons show only their icon, each with an `aria-label` and a matching Bootstrap tooltip naming the action (decision 11); the login buttons, guide link-buttons, and theme menu items still show their text.

## Checks

- Go feature tests: signed-in layout contains Teams, Lookup, Guides, Hall of Fame, Log out in the drawer and no Log in link; signed-out layout (the login page) contains Log in and no Lookup/Guides/Teams/Hall of Fame; active link carries `aria-current="page"`; there is no hand-rolled theme-toggle script (the toggle markup/behaviour comes from `main.js` importing the docs script); theme toggle comes immediately after the brand and before the hamburger; logout is an icon-only button with `aria-label="Log out"`, `data-bs-toggle="tooltip"`, `data-bs-title="Log out"`, and no visible text; icon-only navbar controls have `aria-label` + `data-bs-title`; flash status renders as `alert` with `role="status"`; error renders with `role="alert"`; lookup/roster/recommendations render `.badge` elements with type classes; existing feature tests for guides, teams, HOF, and auth still pass unchanged.
- Game names: a feature test asserts the version selects on Teams, Lookup, and Hall of Fame render `<option value="<slug>">Game Name</option>` (e.g. `<option value="firered">FireRed</option>`); unit tests in `support/pokeapi` assert every allowlisted slug has a label that starts with a capital letter and that an unknown slug falls back to the slug.
- Icon-only action buttons (decision 11): feature tests on Teams, Lookup, and Hall of Fame assert each of the five buttons has `aria-label="<action>"`, `data-bs-toggle="tooltip"`, `data-bs-title="<action>"`, an `aria-hidden` icon, and no visible text; the login page still shows "Continue with GitHub" and "Continue with Discord". The existing submit flows (add, remove, enshrine, look up, delete memorial) still pass.
- Build checks (amended 2026-12-22 by spec 06 for the Go-only toolchain): `go build ./...` and `docker build .` succeed; `layout.html` links the vendored `public/vendor/bootstrap/bootstrap.min.css`, `public/vendor/bootstrap-icons/bootstrap-icons.min.css`, and `public/vendor/bootstrap/bootstrap.bundle.min.js`; `public/js/main.js` holds the tooltip init + color-mode script; `grep` confirms no `tailwindcss` and no hard-coded light colors left in `public/css/app.css`.
- Visual checks (amended 2026-12-22: run by the agent per spec 07 decision 11, with screenshots on the PR; light + dark, 390px + desktop): toggle each option and reload; flip OS dark mode while in Auto; open drawer and navigate every page; hover/focus the theme toggle, hamburger, drawer close, and logout to confirm Bootstrap tooltips appear with the matching action text; confirm logout shows only its icon; check guide table/code readability; check lookup, roster, HOF, login.
