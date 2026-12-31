module github.com/agn1kobi/job-finder

go 1.27

toolchain go1.27.5

require (
	github.com/PuerkitoBio/goquery v1.14.0
	golang.org/x/net v0.65.0
	golang.org/x/oauth2 v0.38.0
)

require (
	github.com/andybalholm/cascadia v1.3.5 // indirect
	golang.org/x/mod v0.44.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/telemetry v0.0.0-20261209163622-71384a4e5764 // indirect
	golang.org/x/tools v0.54.0 // indirect
	golang.org/x/vuln v1.11.0 // indirect
)

tool (
	golang.org/x/tools/cmd/deadcode
	golang.org/x/vuln/cmd/govulncheck
)
