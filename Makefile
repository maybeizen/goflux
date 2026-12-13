.PHONY: fmt fmt-check verify build vet test coverage race fuzz lint vuln check integration

STATICCHECK_VERSION := v0.8.2
GOLANGCI_LINT_VERSION := v2.16.0
GOVULNCHECK_VERSION := v1.11.0
COVERAGE_PROFILE := coverage.out

fmt:
	gofmt -w $$(git ls-files '*.go')

fmt-check:
	@unformatted=$$(gofmt -l $$(git ls-files '*.go' 2>/dev/null || find . -name '*.go' -not -path './.git/*')); \
	if [ -n "$$unformatted" ]; then \
		echo "Unformatted Go files:"; \
		echo "$$unformatted"; \
		exit 1; \
	fi

verify:
	go mod verify

build:
	go build ./...

vet:
	go vet ./...

test:
	go test -count=1 ./...

coverage:
	go test -count=1 -covermode=atomic -coverpkg=./... -coverprofile=$(COVERAGE_PROFILE) ./...
	go tool cover -func=$(COVERAGE_PROFILE)
	go run ./tools/covercheck -profile=$(COVERAGE_PROFILE)
	@rm -f $(COVERAGE_PROFILE)

race:
	go test -race -count=1 ./...

fuzz:
	go test ./model -run='^$$' -fuzz='^FuzzSnowflake$$' -fuzztime=5s
	go test ./model -run='^$$' -fuzz='^FuzzPermissions$$' -fuzztime=3s
	go test ./model -run='^$$' -fuzz='^FuzzReactionEmoji$$' -fuzztime=3s
	go test ./model -run='^$$' -fuzz='^FuzzAuditLogDecode$$' -fuzztime=3s
	go test ./rest -run='^$$' -fuzz='^FuzzEncodeEmojiSegment$$' -fuzztime=3s
	go test ./rest -run='^$$' -fuzz='^FuzzParseWebhookURL$$' -fuzztime=3s
	go test ./gateway -run='^$$' -fuzz='^FuzzDecodeEnvelope$$' -fuzztime=3s
	go test ./gateway -run='^$$' -fuzz='^FuzzBuildGatewayURL$$' -fuzztime=3s
	go test ./gateway -run='^$$' -fuzz='^FuzzZstdDecompress$$' -fuzztime=3s
	go test ./events -run='^$$' -fuzz='^FuzzRegistryDecode$$' -fuzztime=3s

lint:
	go run honnef.co/go/tools/cmd/staticcheck@$(STATICCHECK_VERSION) ./...
	go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION) run ./...

vuln:
	go run golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION) ./...

check: fmt-check verify build vet coverage race fuzz

integration:
	@echo "Opt-in live integration tests require owner-approved test instance and FLUXER_BOT_TOKEN."
	go test -tags=integration -count=1 ./...
