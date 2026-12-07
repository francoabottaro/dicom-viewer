.PHONY: build run test race bench coverage fuzz lint profile build-windows-386 build-windows-amd64 build-linux-amd64 build-linux-386 build-linux-arm64 build-macos-amd64 build-macos-arm64 build-all audit-deps package checksums clean distclean test-scripts tools
build:
	bash scripts/build/build.sh
run:
	go run -tags no_animations ./cmd/viewer $(ARGS)
test:
	go test ./...
race:
	go test -race ./...
bench:
	go test -run='^$$' -bench=. -benchmem ./...
coverage:
	go test -coverpkg=./... -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out
fuzz:
	go test ./internal/infra/dicomfile -run='^$$' -fuzz=FuzzRead -fuzztime=10s
	go test ./internal/infra/archive -run='^$$' -fuzz=FuzzDirectory -fuzztime=10s
lint:
	go vet ./...
	go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 ./...
profile:
	mkdir -p profiles
	go test ./internal/domain/viewport -run='^$$' -bench=BenchmarkImageTransform -cpuprofile=profiles/cpu.pprof -memprofile=profiles/heap.pprof -o profiles/viewport.test
tools:
	go install fyne.io/tools/cmd/fyne@v1.7.5
build-windows-386 build-windows-amd64 build-linux-amd64 build-linux-386 build-linux-arm64:
	bash scripts/build/build.sh $(word 2,$(subst -, ,$@)) $(word 3,$(subst -, ,$@))
build-macos-amd64 build-macos-arm64:
	bash scripts/build/build.sh darwin $(word 3,$(subst -, ,$@))
build-all: build-windows-386 build-windows-amd64 build-linux-amd64 build-linux-386 build-linux-arm64 build-macos-amd64 build-macos-arm64
audit-deps:
	bash scripts/build/audit.sh $(TARGETS)
package:
	bash scripts/build/package.sh $(TARGETS)
	$(MAKE) checksums
checksums:
	bash scripts/build/checksums.sh $(CHECKSUM_ARGS)
clean:
	bash scripts/build/clean.sh
distclean:
	bash scripts/build/distclean.sh
test-scripts:
	python3 -B -m unittest discover -s scripts/tests -v
