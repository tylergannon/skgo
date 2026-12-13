module github.com/tylergannon/skgo/plugins/cli/example

go 1.27.5

ignore (
	./web/node_modules
	./web/src/routes
)

require (
	github.com/mark3labs/mcp-go v1.9.0
	github.com/spf13/cobra v1.10.2
	github.com/tylergannon/devalue/v5 v5.0.0
	github.com/tylergannon/skgo v0.46.3
	github.com/tylergannon/skgo/plugins/cli v0.0.0
)

require (
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/dave/dst v0.28.0 // indirect
	github.com/dlclark/regexp2/v2 v2.14.0 // indirect
	github.com/dop251/goja v0.0.0-20261212152308-d06156346660 // indirect
	github.com/dop251/goja_nodejs v0.0.0-20261204204235-85041cb04762 // indirect
	github.com/fsnotify/fsnotify v1.10.1 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/go-sourcemap/sourcemap v2.1.4+incompatible // indirect
	github.com/google/jsonschema-go v0.4.4 // indirect
	github.com/google/pprof v0.0.0-20261211224611-a146631e369a // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/santhosh-tekuri/jsonschema/v6 v6.0.3 // indirect
	github.com/spf13/cast v1.10.0 // indirect
	github.com/spf13/pflag v1.1.0 // indirect
	github.com/tylergannon/polytype v1.10.0 // indirect
	github.com/tylergannon/structtag v0.1.0 // indirect
	github.com/yosida95/uritemplate/v3 v3.0.2 // indirect
	go.opentelemetry.io/auto/sdk v1.2.2 // indirect
	go.opentelemetry.io/otel v1.48.0 // indirect
	go.opentelemetry.io/otel/log v1.48.0 // indirect
	go.opentelemetry.io/otel/metric v1.48.0 // indirect
	go.opentelemetry.io/otel/trace v1.48.0 // indirect
	golang.org/x/mod v0.44.0 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/term v0.49.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	golang.org/x/time v0.16.0 // indirect
	golang.org/x/tools v0.54.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

replace github.com/tylergannon/skgo => ../../..

replace github.com/tylergannon/skgo/plugins/cli => ..

tool github.com/tylergannon/skgo/cmd/skgo
