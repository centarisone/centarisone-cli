# CentarisOne CLI

`centarisone` talks to the CentarisOne API from a terminal. It uses
`github.com/centarisone/centarisone-go`.

## Status

Local only. The GitHub repository `centarisone/centarisone-cli` stays empty until
the owner says `gas push cli`. Nothing here is published.

`go.mod` replaces the Go SDK with the sibling checkout:

```
replace github.com/centarisone/centarisone-go => ../centarisone-go
```

Remove that `replace` before `gas push cli`, after `gas push go sdk`.

## Requirements

- Go 1.27.5 (pinned in `go.mod`)
- The Go SDK checked out next door at `../centarisone-go`

## Profiles

`centarisone login` and `centarisone config set` take `--api-key`, `--webhook-secret`,
`--base-url`, and `--profile`. They write those values into the config file.
Tests and scripts pass flags. The commands do not open a terminal prompt.

The file is `$XDG_CONFIG_HOME/centarisone/config.toml` when `XDG_CONFIG_HOME` is
set, otherwise `$HOME/.config/centarisone/config.toml`. The file mode is `0600`.
Do not commit it. It holds the API key and webhook secret.

| Profile | Base URL when `--base-url` is omitted |
| --- | --- |
| `local` | `http://127.0.0.1:20010` |
| any other name, including `default` | `https://api.centarisone.com` |

`20010` is the port of a local core.

Environment variables override the file: `CENTARIS_API_KEY`,
`CENTARIS_BASE_URL`, `CENTARIS_WEBHOOK_SECRET`.

```sh
centarisone login --profile local --api-key sk_test_example --webhook-secret whsec_example
centarisone config set --profile default --base-url https://api.centarisone.com
```

## Commands

`centarisone status` calls `Auth.GetSession` and prints the session id
and the environment, `test` or `live`.
An API error prints the `centarisone.Error` fields (`type`, `code`, `message`,
`param`, `request_id`, `status`).

`centarisone trigger <event_type> --forward-to <url>` POSTs a fixture event.
V1 types are `session.created` and `session.revoked`. The body has `id`,
`type`, and `data` (a session object). The `Centaris-Signature` header is
`t=<unix>,v1=<hex>`, HMAC-SHA256 of `<unix>.<raw body>` with the webhook secret.

`centarisone listen` and `centarisone sso verify-token` wait for hub paths. The hub
has no event stream, and the Go SDK and hub have no SSO JWT verify. Both
commands exit non-zero. `listen` returns before any network call.
`verify-token` returns before it reads the token.

## Checks

```sh
go test ./...
go build -o centarisone .
./centarisone --help
```

`.github/workflows/codegen.yml` updates the Go SDK on an `openapi-updated`
dispatch. Do not run it until `gas push go sdk`: `go get @latest` fails while
that GitHub repository is empty. `.github/workflows/release.yml` is release-please
(`go`, minor bumps before 1.0). `.goreleaser.yml` builds `centarisone` for linux,
darwin (amd64 and arm64), and windows. Those files are not run from this checkout.
