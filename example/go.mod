module github.com/tylergannon/skgo/example

go 1.27.5

// web/ is a Go package (it embeds the build), so without this every ./... walk
// descends into web/node_modules looking for Go packages. Route directories
// such as [id] are not Go-nameable; skgo compiles them through
// internal/skgo/_links instead.
ignore (
	./web/node_modules
	./web/src/routes
)

require (
	github.com/dop251/goja v0.0.0-20261212152308-d06156346660
	github.com/tylergannon/devalue/v5 v5.0.0
	github.com/tylergannon/polytype v1.10.0
	github.com/tylergannon/skgo v0.46.3
	go.opentelemetry.io/otel v1.48.0
	go.opentelemetry.io/otel/sdk v1.48.0
)

require (
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/dave/dst v0.28.0 // indirect
	github.com/dlclark/regexp2/v2 v2.14.0 // indirect
	github.com/dop251/goja_nodejs v0.0.0-20261204204235-85041cb04762 // indirect
	github.com/fsnotify/fsnotify v1.10.1 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/go-sourcemap/sourcemap v2.1.4+incompatible // indirect
	github.com/google/pprof v0.0.0-20261211224611-a146631e369a // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/tylergannon/structtag v0.1.0 // indirect
	go.opentelemetry.io/auto/sdk v1.2.2 // indirect
	go.opentelemetry.io/otel/log v1.48.0 // indirect
	go.opentelemetry.io/otel/metric v1.48.0 // indirect
	go.opentelemetry.io/otel/trace v1.48.0 // indirect
	golang.org/x/mod v0.44.0 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/term v0.49.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	golang.org/x/tools v0.54.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

replace github.com/tylergannon/skgo => ../

tool github.com/tylergannon/skgo/cmd/skgo
