# Changelog

All notable changes to this project are documented in this file. The format
follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [0.3.0] - 2026-12-05

### Added

- `ad auth login`, `status` and `logout`: the API key and account name can be
  saved once in the system keychain instead of being exported every time.
  `ALWAYSDATA_API_KEY` still takes precedence.

### Security

- The API key is never a command-line value, is not displayed, and is redacted
  from API error messages.

## [0.2.0] - 2026-11-27

### Added

- Mailboxes: `ad mailbox list`, `show`, `create` and `update`, with mailboxes
  designated by their e-mail address. Quota, note and redirection can be set,
  and the password can be changed. As for DNS records, `create` and `update`
  change nothing without `--apply`.

### Security

- A mailbox password is never a command-line value: it is typed at a hidden
  prompt or read from standard input. `ad` does not display it, and redacts it
  from API error messages.
- A redirection being turned on keeps no local copy unless `--keep-copy` is
  passed, so an earlier copy setting is not silently reused. The preview warns
  when no copy will be kept.

## [0.1.0] - 2026-11-05

### Added

- The `ad` command, to manage an alwaysdata account through its API,
  configured with `ALWAYSDATA_API_KEY` and optionally `ALWAYSDATA_ACCOUNT`.
- DNS records: `ad record list`, `show`, `create` and `update`.
- Preview by default: `create` and `update` change nothing without `--apply`.
- `--json` output, with errors as JSON on stderr, and distinct exit codes for
  API, usage, authentication and not-found errors.
