# 04 — GitHub + Discord Auth

**Status:** Accepted (2026-12-22, owner; built and tested — unchecked acceptance boxes below are still open)
**Amendment (2026-12-24, owner):** login wall: every page except login, OAuth and `/up` requires sign-in, and a signed-out visitor is redirected to `/login`.
**Stack:** stock Laravel Go auth (framework social login + registered OAuth2 provider pattern, per mtgPrice)

## Goal

Typical Laravel-app accounts with OAuth via GitHub and Discord only. No email/password, no Auth0/HubSpot.

## Known facts

- mtgPrice precedent: GitHub via the framework's social login, Discord as a registered OAuth2 provider; same verified email on a second provider links into the existing account instead of creating a duplicate; new accounts need a verified email; cancelled logins return to the login page; banned users (until `ban_expires`) are logged out on next request and refused re-login.
- Current poke app uses Better Auth (GitHub + email/password) — the rewrite drops passwords entirely.

## Scope

In scope:
- Login page with GitHub + Discord buttons only; sessions + logout; every page except login, OAuth and `/up` requires sign-in, and a guest is redirected to login, then back to the page they asked for. A new public page needs owner approval (spec 07 decision 6).
- Account linking: second provider with the same verified email links to the existing user, never duplicates.
- Verified email required for new accounts; unverified/cancelled OAuth flow returns to login with a message.
- Per-user scoping everywhere (teams, memorials): another user's id reads as not-found, never forbidden-or-leak.
- Minimal roles/bans carried over only as needed for abuse (defer full admin matrix unless the teams spec requires it).

Out of scope: email/password storage, resets, Auth0/HubSpot, additional providers, public profile pages.

## Acceptance

- [ ] Guest hitting any page redirects to login; login page shows GitHub + Discord only.
- [ ] GitHub login with verified email creates an account; same verified email via Discord links to it (one user, two providers).
- [ ] Unverified email or cancelled OAuth → back to login with a message, no account created.
- [ ] User A cannot read User B's team or memorial by id (not-found, same as missing).
- [ ] Logout ends the session; next team request redirects to login.

## Go test checks (`go test ./...`)

- Feature tests with subsystem fakes: OAuth callback happy path (GitHub creates, Discord links on same verified email), unverified email refused, cancelled flow → login redirect, guest → login redirect on every page (`TestGuestIsRedirectedToLogin`), login returns to the intended page, cross-user id → 404, logout clears session.
- No live OAuth, no real email delivery, no external network in tests.
