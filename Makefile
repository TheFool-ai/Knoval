.PHONY: check-arch fmt test test-integration build

GO ?= go
MODULES := \
	backend/modules/agent \
	backend/modules/workspace \
	backend/modules/asset \
	backend/modules/compile \
	backend/infra \
	backend/app \
	backend/tests

check-arch:
	@bash scripts/check-arch.sh

fmt:
	@for mod in $(MODULES); do \
		if [ ! -d "$$mod" ]; then continue; fi; \
		echo "Formatting $$mod..."; \
		(cd $$mod && $(GO) fmt ./...); \
	done

test: check-arch
	@for mod in $(MODULES); do \
		if [ "$$mod" = "backend/tests" ] || [ ! -d "$$mod" ]; then continue; fi; \
		echo "Testing $$mod..."; \
		(cd $$mod && $(GO) test -race ./...); \
	done

test-integration: check-arch
	@echo "Running integration tests in backend/tests..."
	@(cd backend/tests && $(GO) test -race -tags=integration ./...)

build: check-arch
	@echo "Building knova binary (supports mode=all|api|worker)..."
	@(cd backend/app && $(GO) build -o ../../bin/knova .)
