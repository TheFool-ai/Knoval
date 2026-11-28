package infra_test

import (
	"testing"

	"knova/backend/infra/db"
	"knova/backend/infra/materialize"
	"knova/backend/infra/search"
	"knova/backend/infra/storage"
)

func TestInfraContractSkeleton(t *testing.T) {
	var _ db.TxManager
	var _ storage.ObjectStore
	var _ search.ChannelIndex
	var _ materialize.Dispatcher
}
