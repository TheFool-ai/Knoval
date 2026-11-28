.PHONY: check-arch fmt test test-integration build

GO ?= go
MODULES := \
	backend/modules/agent \
	backend/modules/workspace \
	backend/modules/asset \
	backend/modules/compile \
	backend/infra \
	backend/apps/api \
	backend/apps/worker \
	backend/tests

check-arch:
	@bash scripts/check-arch.sh

fmt:
	@for mod in $(MODULES); do \
		echo "Formatting $$mod..."; \
		(cd $$mod && $(GO) fmt ./...); \
	done

test: check-arch
	@for mod in $(MODULES); do \
		if [ "$$mod" = "backend/tests" ]; then continue; fi; \
		echo "Testing $$mod..."; \
		(cd $$mod && $(GO) test -race ./...); \
	done

test-integration: check-arch
	@echo "Running integration tests in backend/tests..."
	@(cd backend/tests && $(GO) test -race -tags=integration ./...)

build: check-arch
	@echo "Building api..."
	@(cd backend/apps/api && $(GO) build -o ../../../bin/knova-api ./cmd/api)
	@echo "Building worker..."
	@(cd backend/apps/worker && $(GO) build -o ../../../bin/knova-worker ./cmd/worker)
