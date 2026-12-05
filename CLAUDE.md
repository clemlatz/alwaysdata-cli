# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

`ad` is a Go CLI (cobra) for the [alwaysdata API](https://api.alwaysdata.com/v1/), covering DNS records and mailboxes. It is meant to be used by a human and by an AI assistant. See `README.md` for usage and current limits.

## Commands

```sh
go build -o ad .
go test ./...
go test -count=1 ./internal/cli -run '^TestMailboxWarnsWhenNoCopyIsKept$' -v   # single test
gofmt -l . && go vet ./...
```

## Using `ad` against a real account

The tool acts on live DNS and mail. `create` and `update` are previews unless `--apply` is passed: show the preview and get the user's agreement before applying. `ad` cannot delete anything, so whatever a test creates has to be removed by hand in the web interface. Never display a mailbox password.

## Architecture

- `internal/api`: HTTP client and one file per resource. No CLI concerns.
- `internal/cli`: cobra commands, input validation, previews and rendering.
- `internal/credentials`: the saved API key, behind a `Store` interface backed by the system keychain.

Points that span several files:

- **Entry point and testability.** `main.go` calls `cli.Execute()`, a thin wrapper over `cli.Run(args, env, stdout, stderr)`. Everything external comes through `Env` (API key, account, base URL, credential store, password, API key and account readers), so command tests run the whole CLI in-process against an `httptest` server. Records use `fakeAPI` (`record_read_test.go`), mailboxes use `fakeMail` (`mailbox_test.go`), the keychain is replaced by `fakeStore` (`credentials_test.go`). Tests must never touch the real keychain.
- **Errors and exit codes.** `api.Error` has a `Kind` that selects the exit code (1 API, 2 usage, 3 authentication, 4 not found) and the name in `--json` errors. `Run` renders every error; any error that is not an `*api.Error`, such as cobra's own, counts as a usage error.
- **Write flow.** Resolve names to ids, read the current state if updating, validate, then either render a preview or, with `--apply`, write and read the resource back. Records and mailboxes each have their own preview type and renderers; this duplication was chosen over a generic layer.
- **Partial updates.** `RecordPatch` and `MailboxPatch` use pointer fields, so only the flags actually passed are sent.
- **Output.** `--json` re-encodes the Go structs, not the raw API response: a field missing from a struct is never shown.

## API behavior

The alwaysdata docs do not fully describe response shapes, so make test fakes reproduce what the real API sends, byte for byte. Decoding a fake response and re-encoding it once hid a bug (`100.0` became `100`).

- The `domain` link is `{"href": "/v1/domain/<id>/"}` in responses, but an integer on POST.
- Creation may return no body: the new id then comes from the `Location` header.
- `quota_storage` (mailboxes) is a decimal number such as `100.0`.
- Lists are filtered by domain on the client, even when a filter is sent to the server.

## API key invariants

- `ALWAYSDATA_API_KEY` set: key and account both come from the environment and the keychain is not read. Otherwise the saved key, with `ALWAYSDATA_ACCOUNT` overriding the saved account.
- The key is never a flag value or printed. Argument and flag errors of `auth` commands are fixed messages that never quote input, and API error bodies are redacted.

## Mailbox invariants

- `api.Mailbox` deliberately has no password field, although GET returns one.
- The password is never a flag value. It is read only on `--apply`, after all validation, and redacted from API error messages, including JSON-escaped forms. `--password=value` must not be echoed by flag parsing errors.
- Disabling a redirection leaves `redirect_to` and `redirect_local_copy` set on the server. Turning one on therefore always sends `redirect_local_copy` explicitly (false unless `--keep-copy`).

## Conventions

- Code comments are in French. Help text and new user-facing messages are in English; some older error messages are still in French.
- User-visible changes go in `CHANGELOG.md` (Keep a Changelog). Releases are annotated `vX.Y.Z` tags with a GitHub release built from the changelog section.
- Design specs and implementation plans live in `docs/superpowers/`.
- The repository is public: keep real domains, addresses and account identifiers out of code, tests and docs (use `example.org`).
