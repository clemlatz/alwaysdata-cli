# Mailbox management: design

## Intent
Let the owner (and an AI assistant on their behalf) create and modify alwaysdata
mailboxes with `ad`. No deletion.

## Scope
- `ad mailbox list [domain]`, `show <address>`
- `ad mailbox create <address>`: password (required), `--quota <MB>`, `--note`,
  `--redirect-to` (repeatable or comma/space separated), `--keep-copy`
- `ad mailbox update <address>`: `--password`, `--quota`/`--no-quota`, `--note`,
  `--redirect-to` (replaces the list)/`--no-redirect`,
  `--keep-copy`/`--no-keep-copy`
- Writes are previewed unless `--apply`.

Non-goals: delete, rename, autoresponder, anti-spam, purge, Sieve, mailbox rules.

## Rules
- Mailboxes are addressed by e-mail address (domain resolved, name matched
  case-insensitively). Creating an existing address is a usage error.
- A newly enabled redirection (at create, or on a mailbox whose redirection was
  off) sends `redirect_local_copy` explicitly: false unless `--keep-copy`, so a
  leftover value is never silently reused. On an already active redirection it
  only changes with `--keep-copy`/`--no-keep-copy`.
- The copy flags need a redirection that is active after the change.
- A preview warns when the result forwards mail without keeping a local copy.
- Quota must be > 0. `--no-quota` sends `quota_enabled: false` only.

## Password
- Never a command-line value. `--password` on update is a boolean.
- Read only on `--apply`, after all validation. Terminal: hidden prompt on
  stderr, typed twice. Otherwise: first line of stdin (matches `pass show`).
  Empty is refused.
- Never decoded from API responses, never printed (previews say only that it
  will be set), and redacted from API error messages.

## Approaches
1. Mirror the record resource (own model, preview and renderers). Small, uses a
   tested pattern, some repetition. **Chosen.**
2. Generic resource/preview layer for records and mailboxes. Less repetition,
   but refactors working code for only two resources.

## API assumptions (not verified against a real account)
Source: https://api.alwaysdata.com/v1/mailbox/doc/ lists the fields.
`/mailbox/` and `/mailbox/<id>/` with GET, POST, PATCH, the `domain` link shape
`{"href": ...}`, and an integer `domain` on POST are assumed to behave like
`/record/`, whose behavior was verified. `redirect_to` is a space-separated
string. The list is filtered by domain on the client.

## Language
New help and messages are in English. Existing French messages are left as is.

## Verified against the real API (2026-11-27)
- The assumptions above hold for list, get, POST and PATCH.
- `quota_storage` is returned as a decimal number (`100.0`).
- GET returns a `password` field that is not always empty; `ad` ignores it.
- Disabling a redirection or a quota keeps `redirect_to`,
  `redirect_local_copy` and `quota_storage`.
- Not verified: mailbox login and mail delivery.
