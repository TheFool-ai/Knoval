//go:build integration

package tests

import (
	"testing"

	_ "knova/backend/infra/search"
	_ "knova/backend/modules/agent"
	_ "knova/backend/modules/asset"
	_ "knova/backend/modules/compile"
	_ "knova/backend/modules/workspace"
)

func TestIntegrationSkeleton(t *testing.T) {
	// TODO: add cross-module integration tests.
}
