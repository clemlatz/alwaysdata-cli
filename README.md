# alwaysdata CLI

Command-line tool for the [alwaysdata API](https://help.alwaysdata.com/en/development/api/).
DNS records and mailboxes (list, show, create, update). Designed to be used
both by a human and by an AI assistant (`--json`, detailed `--help`).

## Install

```sh
go build -o ad .
```

## Configuration

Create an API token in your alwaysdata profile, then save it once:

```sh
ad auth login      # asks for the key (hidden) and the account name (optional)
ad auth status     # which key is used, and whether the API accepts it
ad auth logout     # removes the saved key
```

`login` checks the key against the API and saves it, with the account name, in
the system keychain (macOS Keychain, Windows Credential Manager, or Secret
Service on Linux). Only one account is saved. The key is never a command-line
value; it can also be piped, in which case the account only comes from
`--account`:

```sh
pass show alwaysdata/api-key | ad auth login --account myaccount
```

Environment variables take precedence over the saved key (with `--json`, `login`
and `logout` report it as `environment_overrides`):

```sh
export ALWAYSDATA_API_KEY=...      # use this key instead of the saved one
export ALWAYSDATA_ACCOUNT=...      # account name (optional)
```

With `ALWAYSDATA_API_KEY` set, the saved account is ignored too. With only
`ALWAYSDATA_ACCOUNT` set, it replaces the saved account.

On a Linux machine without a Secret Service (a headless server, typically),
`login` fails: use the environment variable. `logout` then says that nothing was
removed.

On macOS the key is stored through the `security` tool, so another program
running in your session, an AI assistant included, may be able to read it back.

## Usage

```sh
ad record list example.org [--type TXT]
ad record show 123456
ad record create example.org --type TXT --name _verify --value "token"
ad record update 123456 --ttl 600
```

### Mailboxes

```sh
ad mailbox list [example.org]
ad mailbox show contact@example.org
ad mailbox create contact@example.org --quota 2000 --note "Front desk"
ad mailbox update contact@example.org --redirect-to me@other.net --keep-copy
ad mailbox update contact@example.org --password --apply
```

The password is never a command-line value. It is asked for only with `--apply`,
typed twice at a hidden prompt. When standard input is not a terminal, its first
line is used instead:

```sh
pass show mail/contact | ad mailbox create contact@example.org --apply
```

It is never printed. An assistant should either let you run this command, or
pipe the password straight from a password manager without displaying it.

`--redirect-to` (repeatable or comma-separated) replaces the whole list of
destinations. When it turns a redirection on, **no copy is kept in the mailbox**
unless you add `--keep-copy`. On an active redirection, the copy setting only
changes with `--keep-copy` or `--no-keep-copy`. `--no-redirect` stops
forwarding, and `--no-quota` removes the storage limit.

### Previews and output

`create` and `update` only show a before/after **preview**. Nothing is written
until you re-run the same command with `--apply`. An assistant using this tool
should show you the preview and wait for your agreement before applying.

Add `--json` for API objects on stdout (mailboxes only include the fields `ad`
manages, never the password); errors are then JSON on stderr.

Exit codes: 0 success, 1 API error, 2 usage error, 3 authentication, 4 not found.

## Limits

- No deletion yet: use the alwaysdata web interface.
- Mailboxes cannot be renamed. Auto-responder, anti-spam, purge, Sieve and
  mailbox rules are not managed.
- For DNS records, only `value`, `ttl`, `priority` and `annotation` can be updated; system
  records (such as SOA) are refused.

## License

[MIT](LICENSE)
