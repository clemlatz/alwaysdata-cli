# Stored authentication: design

## Intent
Save the API key once, so it no longer has to be provided on every use. One
account only.

## Commands
- `ad auth login [--account <name>]`: reads the key, checks it against the API,
  then saves key and account, replacing any previous ones.
  - Terminal: hidden prompt for the key, then a prompt for the optional account
    name unless `--account` was passed.
  - Otherwise: the key is the first line of stdin; the account comes only from
    `--account`.
  - A key the API refuses, or that cannot be checked, is not saved.
- `ad auth status`: where the credentials come from (environment, keychain or
  none), the account name, and whether the API accepts the key. Supports
  `--json`. Without credentials, or with a refused key, exits 3.
- `ad auth logout`: removes the saved credentials. Succeeds if there are none,
  and also, saying nothing was removed, when no keychain is reachable. A keychain
  that fails (locked, refused) is still an error.
  Says so if `ALWAYSDATA_API_KEY` is still set.

None of them needs `--apply`: they only change local state.

## Precedence
- `ALWAYSDATA_API_KEY` set: key and account both come from the environment. The
  saved account is never combined with another key, and the keychain is not read.
- Otherwise: the saved key, with `ALWAYSDATA_ACCOUNT` overriding the saved
  account when set.

## Rules
- The key is never a flag value, never printed, and redacted from error messages.
- The keychain is read only when a command needs the API and
  `ALWAYSDATA_API_KEY` is not set.
- Missing or unavailable keychain is an authentication error (exit 3) that
  points to the environment variables.
- Messages for a missing or refused key mention `ad auth login`.

## Storage
One system keychain entry (service `alwaysdata-cli`) holding the key and the
account, through `github.com/zalando/go-keyring`. The keychain is reached through
`Env`, so command tests never touch the real one.

## Non-goals
Several accounts or profiles, a configuration file, calling a password manager.

## Approaches
1. System keychain. Encrypted at rest and simple to use; adds a dependency and
   does not work on a headless Linux without a Secret Service. **Chosen.**
2. Configuration file with mode `0600`. No dependency, works everywhere, but the
   key is in clear text.
3. Saved command (such as `op read`). No secret stored by `ad`, but requires a
   password manager and slows every call.

## Known limit
On macOS the library uses the `security` tool, so another program running in the
user's session, an assistant included, may be able to read the key back.

## Left to the builder
Wording of messages, code layout, and which cheap API call checks the key.

## Documentation
README, CHANGELOG, help text and CLAUDE.md.

## Verified for real (2026-12-05, macOS)
- `login` from a pipe and from a terminal (hidden key, empty account), then
  `status`, a record list and `logout`, against the real keychain and API.
- A bogus key is refused with a 401 and not saved.
- After the review fixes: the pipe path again, `environment_overrides`, and an
  unreadable entry (`status` names the keychain, `logout` removes it).
- Not verified: Ctrl-C during the prompt, a token that needs an account name,
  Linux and Windows keychains.
