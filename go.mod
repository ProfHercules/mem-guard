module github.com/ProfHercules/mem-guard

go 1.26.0

require (
	github.com/stretchr/testify v1.11.1
	golang.org/x/tools v0.44.0
)

require (
	fillmore-labs.com/scopeguard v0.0.6 // indirect
	github.com/davecgh/go-spew v1.1.1 // indirect
	github.com/pmezard/go-difflib v1.0.0 // indirect
	golang.org/x/mod v0.35.0 // indirect
	golang.org/x/sync v0.20.0 // indirect
	golang.org/x/sys v0.43.0 // indirect
	golang.org/x/telemetry v0.0.0-20260409153401-be6f6cb8b1fa // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

tool (
	fillmore-labs.com/scopeguard
	golang.org/x/tools/cmd/deadcode
	golang.org/x/tools/cmd/goimports
)
