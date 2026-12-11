module github.com/tylergannon/skgo/plugins/windows-shell

go 1.27.5

require (
	github.com/tylergannon/devalue/v5 v5.0.0
	github.com/tylergannon/polytype v1.10.0
	github.com/tylergannon/skgo v0.41.0
	github.com/tylergannon/skgo/plugins/native-client v0.1.0
)

require (
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/dlclark/regexp2/v2 v2.14.0 // indirect
	github.com/dop251/goja v0.0.0-20261210182859-bc3d2a2b584b // indirect
	github.com/dop251/goja_nodejs v0.0.0-20261204204235-85041cb04762 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/go-sourcemap/sourcemap v2.1.4+incompatible // indirect
	github.com/google/pprof v0.0.0-20261211003111-86669d442c0a // indirect
	go.opentelemetry.io/auto/sdk v1.2.2 // indirect
	go.opentelemetry.io/otel v1.48.0 // indirect
	go.opentelemetry.io/otel/log v1.48.0 // indirect
	go.opentelemetry.io/otel/metric v1.48.0 // indirect
	go.opentelemetry.io/otel/trace v1.48.0 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/text v0.45.0 // indirect
)

replace github.com/tylergannon/skgo => ../..

replace github.com/tylergannon/skgo/plugins/native-client => ../native-client
