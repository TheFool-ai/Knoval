package materialize

import (
	"context"

	"knova/backend/modules/asset"
)

// Dispatcher routes published artifact events to their physically isolated channel materializer.
type Dispatcher interface {
	Dispatch(ctx context.Context, evt asset.MaterializeEvent) error
}
