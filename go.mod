module github.com/ProfHercules/mem-guard

go 1.27.0

require (
	github.com/stretchr/testify v1.12.1
	golang.org/x/tools v0.49.0
)

require (
	fillmore-labs.com/scopeguard v0.0.7 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
	golang.org/x/mod v0.40.0 // indirect
	golang.org/x/sync v0.22.0 // indirect
	golang.org/x/sys v0.47.0 // indirect
	golang.org/x/telemetry v0.0.0-20260828145429-86cb5733f5b7 // indirect
)

tool (
	fillmore-labs.com/scopeguard
	golang.org/x/tools/cmd/deadcode
	golang.org/x/tools/cmd/goimports
)
