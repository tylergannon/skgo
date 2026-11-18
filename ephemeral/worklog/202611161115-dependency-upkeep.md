# Dependency upkeep — 2026-11-16

decision: Frontend pins are current at Kit 3.2.0, Svelte 5.57.3, VitePlus core 1.6.0, Vitest 5.1.0, and Node types 26.6.6. TypeScript 7.0.2 remains incompatible with Kit 3's declared TypeScript 6 range.

decision: Keep the new Go-module upgrades in their own maintenance candidate, following the released frontend candidate, so compatibility failures remain attributable.

friction: Independent review launch session 596bc544-82b4-4799-afa1-2c16f5e6b0b5 failed before review because its configured Claude provider returned HTTP 401 Invalid API key. Preserve the candidate and retry the required review after the provider credential is repaired; do not publish, release, or adopt without that gate.

decision: Rebasing on origin/main's post-release test/new-command changes leaves the candidate focused on dependency metadata. Goja advanced to v0.0.0-20261116234614-2eded47d7035; external generated-consumer modules retain their established local replacement requirement versions after go get attempted to substitute the published SKGO v0.46.3.

friction: Retried independent review after rebasing and full qualification. Session ee753003-de01-4378-ac93-a0f3667af528 again failed before producing an artifact: the configured Claude provider returned HTTP 401 Invalid API key. This is a repeated external credential failure, not review clearance; do not publish the candidate until a review artifact exists.

finding: On 2026-11-18, Goja advanced to v0.0.0-20261118114658-c834042d0ac7 with regexp2/v2 2.13.1, pprof 20261118010117, x/net 0.63.0, and x/tools 0.53.0 across the eight workspace graphs. Preserve each plugin and example module's established older SKGO requirement under its local replace; `go get -u ./...` silently raised those requirement floors and broke isolated generated-consumer builds.

correction: `TestLiveCancellationTearsDownOnceAndDropsLateValues` could check the producer's deferred cleanup immediately after receiving its late-yield signal. The server deliberately returns on cancellation without waiting for that goroutine. Synchronize the assertion on producer cleanup; the focused check now passes 100 runs and the full suite passes.

finding: Live npm on 2026-11-18 reports SvelteKit 3.3.1, Svelte 5.58.0, VitePlus 1.7.0, and Vitest 5.1.1. The released frontend line is therefore stale. Keep the Go dependency candidate independently reviewable, but do not publish it as a freshness-clearing release; begin and qualify the Kit 3.3.x compatibility lane next.
