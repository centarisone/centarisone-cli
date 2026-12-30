# CentarisOne CLI

`centarisone` signs in to CentarisOne as a service account from a terminal, and checks that sign-in. It uses
`github.com/centarisone/centarisone-go`.

## Status

Not released yet. `go.mod` pins a commit of the Go SDK until the SDK has a first release.

## Requirements

- Go 1.27.5 (pinned in `go.mod`)

## Sign in

The CLI works as a service account: a confidential application in CentarisOne with a service account.

```sh
pbpaste | centarisone login --issuer https://auth.example.com --client-id <client ID>
centarisone status
```

`centarisone login` stores the issuer, client ID and client secret in a profile. It sends nothing. The
secret comes from standard input or from `CENTARISONE_CLIENT_SECRET`. When both hold one and they
differ, `login` stops. In a script that sets the variable, add `</dev/null`, because `login` reads
standard input to its end. There is no flag for it,
because a flag stays in the history of the shell. The profile `local` uses `http://127.0.0.1:20010`, a
core on this machine, when `--issuer` is omitted.

`centarisone status` gets a token, checks it, and prints the client ID, the project number and when the
token expires. It never prints the token.

## Profiles

`--profile <name>` picks a profile; without it the name is `default`. The file is
`$XDG_CONFIG_HOME/centarisone/config.toml` when `XDG_CONFIG_HOME` is set, otherwise
`$HOME/.config/centarisone/config.toml`. The file mode is `0600`. Do not commit it. It holds the client
secret in plain text.

`CENTARISONE_ISSUER`, `CENTARISONE_CLIENT_ID` and `CENTARISONE_CLIENT_SECRET` together replace the
profile. With only some of them set, `status` stops, so that a secret never goes to another issuer.
After a `login` with an exported `CENTARISONE_CLIENT_SECRET`, unset it.

This CLI no longer uses API keys. A profile that has one asks for a new `centarisone login`.

## Checks

```sh
go test ./...
go build -o centarisone .
./centarisone --help
```

`.github/workflows/ci.yml` runs `gofmt`, `go vet` and `go test -race` on a pull request and on `main`.

`.github/workflows/codegen.yml` updates the Go SDK on an `openapi-updated`
dispatch. `.github/workflows/release.yml` is release-please
(`go`, minor bumps before 1.0). `.goreleaser.yml` builds `centarisone` for linux,
darwin and windows, each for amd64 and arm64. See [Release](#release).

## Release

release-please opens a release pull request on `main`.

1. Read the release pull request.
2. Merge the release pull request. release-please then makes the tag `v<version>` and a draft release.
3. Wait until the job `build` of the workflow `.github/workflows/publish.yml` passes.
4. Approve the deployment to the environment `release` within 30 days.

The job `publish` then adds the archives and the checksums file to the draft release and publishes it. Do not publish the draft by hand. Nobody can move or delete a tag.

If the workflow `release` fails, run it again before you run `publish` again. If the version then has two drafts, delete the empty one.

If the workflow `publish` fails:

- If the cause is temporary, run the failed jobs again within 30 days. Then approve the deployment again.
- If the code or the workflow has an error, merge a `fix` commit into `main`. Then release the next version and delete the draft of the failed one.
