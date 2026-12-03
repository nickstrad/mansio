# Local SQLite and HTTP benchmarks and test gates.
FUZZTIME ?= 30s
CONFIG ?= smoke
# ---------------------------------------------------------------------------------------------------------
# sqlbench: one goroutine (actor) per SQLite database under open-loop generated load; tests, fuzzing, coverage
# and benchmark runs of the actor and its load generator. Results: docs/notes/sqlbench/.
#
#   make sqlbench-test                   vet + unit/integration tests, -race and -tags noassert
#   make sqlbench-e2e                    build the binary and run it end to end (-tags e2e)
#   make sqlbench-check                  gofmt + sqlbench-test + sqlbench-e2e
#   make sqlbench-fuzz                   every sqlbench fuzz target for FUZZTIME each, under the bench lock
#   make sqlbench-cover                  coverage of sqlbench packages (per function, lowest first)
#   make sqlbench-run CONFIG=smoke       build, run configs/$(CONFIG).json under the bench lock, print the report

SQLBENCH_PKGS := ./internal/actor ./internal/bench ./internal/panicx ./internal/load ./internal/stats ./internal/schema \
                 ./internal/workload ./internal/retry ./internal/outcome ./internal/sqlitedsn ./cmd/bench/sqlbench ./queries
SQLBENCH_FUZZ := internal/actor:FuzzActorModel internal/schema:FuzzGenerate internal/workload:FuzzStatementsRun \
                 internal/load:FuzzPacerSendsTheIntegratedRate internal/stats:FuzzRecordFormatRoundTrip \
                 internal/retry:FuzzDelayBounds internal/outcome:FuzzParse

.PHONY: sqlbench-test sqlbench-e2e sqlbench-check sqlbench-fuzz sqlbench-cover sqlbench-run

sqlbench-test:
	go vet $(SQLBENCH_PKGS)
	go test -race -count=1 $(SQLBENCH_PKGS)
	go test -count=1 -tags noassert $(SQLBENCH_PKGS)

sqlbench-e2e:
	go test -count=1 -tags e2e ./cmd/bench/sqlbench

sqlbench-check:
	@test -z "$$(gofmt -l $(patsubst ./%,%,$(SQLBENCH_PKGS)))" || (echo "needs gofmt:"; gofmt -l $(patsubst ./%,%,$(SQLBENCH_PKGS)); exit 1)
	$(MAKE) sqlbench-test sqlbench-e2e

sqlbench-fuzz:
	LOCK_WHO=sqlbench scripts/lock.sh results/.bench-lock sh -c 'set -e; for t in $(SQLBENCH_FUZZ); do \
		go test -run="^$$" -fuzz="^$${t#*:}$$" -fuzztime=$(FUZZTIME) ./$${t%%:*}; done'

sqlbench-cover:
	go test -count=1 -coverpkg=$$(echo $(SQLBENCH_PKGS) | tr ' ' ,) -coverprofile=results/sqlbench-cover.out $(SQLBENCH_PKGS) >/dev/null
	go tool cover -func=results/sqlbench-cover.out | sort -k3 -n | head -25
	go tool cover -func=results/sqlbench-cover.out | tail -1

sqlbench-run:
	scripts/run.sh configs/$(CONFIG).json

# ---------------------------------------------------------------------------------------------------------
# front: agentd's network front (tickets, admission, wire codes) and the frontbench load client.
# Results: docs/notes/front/.
#
#   make front-test                      vet + tests, -race and -tags noassert
#   make front-e2e                       build agentd + frontbench and run them together (-tags e2e)
#   make front-check                     gofmt + front-test + front-e2e
#   make front-fuzz                      every front fuzz target for FUZZTIME each, under the bench lock
#   make front-bench                     the frontbench matrix (results: docs/notes/front/README.md), under the bench lock

FRONT_PKGS := ./internal/ticket/... ./internal/front/... ./cmd/agentd ./cmd/bench/frontbench
FRONT_DIRS := internal/ticket internal/front cmd/agentd cmd/bench/frontbench
FRONT_FUZZ := internal/ticket:FuzzVerify internal/front:FuzzDecodeRequest internal/front:FuzzLimiterModel

.PHONY: front-test front-e2e front-check front-fuzz front-bench

front-test:
	go vet $(FRONT_PKGS)
	go test -race -count=1 $(FRONT_PKGS)
	go test -count=1 -tags noassert $(FRONT_PKGS)

front-e2e:
	go test -count=1 -tags e2e ./cmd/bench/frontbench

front-check:
	@test -z "$$(gofmt -l $(FRONT_DIRS))" || (echo "needs gofmt:"; gofmt -l $(FRONT_DIRS); exit 1)
	$(MAKE) front-test front-e2e

front-fuzz:
	LOCK_WHO=front scripts/lock.sh results/.bench-lock sh -c 'set -e; for t in $(FRONT_FUZZ); do \
		go test -run="^$$" -fuzz="^$${t#*:}$$" -fuzztime=$(FUZZTIME) ./$${t%%:*}; done'

front-bench:
	LOCK_WHO=front scripts/lock.sh results/.bench-lock scripts/front/bench.sh
