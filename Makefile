.PHONY: all build build-llama test test-race vet bench eval verify-gui install uninstall clean release-check

RS_BIN := dist/bin/rs
MODEL_PRESET ?= qwen3.5-0.8b

all: vet test build

build:
	@mkdir -p dist/bin
	CGO_ENABLED=1 go build -trimpath -ldflags="-s -w" -o $(RS_BIN) ./cmd/rs
	@ls -lh $(RS_BIN)

build-llama:
	./scripts/build-llama.sh

download-model:
	./scripts/download-model.sh "$$HOME/.local/share/rs/models" "$(MODEL_PRESET)"

vet:
	go vet ./...

test:
	go test -v ./...

test-race:
	go test -race -count=1 ./...

bench:
	go test -bench=BenchmarkClassifyFastPath -benchmem ./internal/nlp

eval: build
	python3 eval/bench_models.py --skip-llm

eval-llm: build
	python3 -u eval/bench_models.py

verify-gui: build
	python3 eval/verify_gui.py

install: build
	./scripts/install.sh

uninstall:
	./scripts/uninstall.sh

release-check: vet test-race build eval
	bash -n scripts/build-llama.sh scripts/download-model.sh scripts/install.sh scripts/uninstall.sh scripts/setup-arch.sh scripts/setup-ubuntu.sh
	@echo "Release checks passed!"

clean:
	rm -rf dist/
