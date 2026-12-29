module github.com/centarisone/centarisone-cli

go 1.27.5

require (
	github.com/centarisone/centarisone-go v0.0.0
	github.com/pelletier/go-toml/v2 v2.2.4
	github.com/spf13/cobra v1.10.1
)

require (
	github.com/apapsch/go-jsonmerge/v2 v2.0.0 // indirect
	github.com/golang-jwt/jwt/v5 v5.4.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/oapi-codegen/runtime v1.10.0 // indirect
	github.com/spf13/pflag v1.0.9 // indirect
)

// Remove this replace before gas push cli, after gas push go sdk.
replace github.com/centarisone/centarisone-go => ../centarisone-go
