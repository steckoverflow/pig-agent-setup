module pig.local/web

go 1.26.0

// PiG replaces this requirement with its staged, version-matched SDK at build time.
// The pinned version lets `go test ./...` resolve the SDK outside PiG.
require github.com/MichaelKinsy/PiG/extensions/sdk v0.9.0

require golang.org/x/net v0.63.0

require golang.org/x/text v0.44.0 // indirect
