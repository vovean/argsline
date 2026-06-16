.PHONY: lint lint-fix lint-bin

# Runs the custom binary (with argsline) when present, otherwise falls back
# to plain golangci-lint so colleagues without the binary are not blocked.
lint:
	@if [ -x ./bin/custom-gcl ]; then \
		./bin/custom-gcl run --config=.golangci.custom.yml; \
	else \
		echo ">> ./bin/custom-gcl not found, running plain golangci-lint (argsline skipped; build it with 'make lint-bin')"; \
		golangci-lint run; \
	fi

lint-fix:
	@if [ -x ./bin/custom-gcl ]; then \
		./bin/custom-gcl run --config=.golangci.custom.yml --fix; \
	else \
		echo ">> ./bin/custom-gcl not found, running plain golangci-lint (argsline skipped; build it with 'make lint-bin')"; \
		golangci-lint run --fix; \
	fi

# Builds ./bin/custom-gcl from .custom-gcl.yml (requires golangci-lint + Go).
lint-bin:
	golangci-lint custom
