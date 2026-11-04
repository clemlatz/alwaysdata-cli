# alwaysdata CLI

Command-line tool for the [alwaysdata API](https://help.alwaysdata.com/en/development/api/).
First version: DNS records (list, show, create, update). Designed to be used
both by a human and by an AI assistant (`--json`, detailed `--help`).

## Install

```sh
go build -o alwaysdata .
```

## Configuration

```sh
export ALWAYSDATA_API_KEY=...      # API token, from your alwaysdata profile
export ALWAYSDATA_ACCOUNT=...      # account name (optional)
```

## Usage

```sh
alwaysdata record list example.org [--type TXT]
alwaysdata record show 123456
alwaysdata record create example.org --type TXT --name _verify --value "token"
alwaysdata record update 123456 --ttl 600
```

`create` and `update` only show a before/after **preview**. Nothing is written
until you re-run the same command with `--apply`. An assistant using this tool
should show you the preview and wait for your agreement before applying.

Add `--json` for raw API objects on stdout; errors are then JSON on stderr.

Exit codes: 0 success, 1 API error, 2 usage error, 3 authentication, 4 not found.

## Limits

- No deletion yet: delete test records from the alwaysdata web interface.
- Only `value`, `ttl`, `priority` and `annotation` can be updated; system
  records (such as SOA) are refused.
