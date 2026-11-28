package asset_test

import (
	"testing"

	"knova/backend/modules/asset"
)

func TestAssetContractSkeleton(t *testing.T) {
	var _ asset.Kernel
	var _ asset.TypeAdapter
	var _ asset.Materializer
	var _ asset.PublishGate
	var _ asset.PointInTimeReader
	var _ asset.FeedbackSink

	if asset.DefaultConfirmMode("fact") != asset.ConfirmAuto {
		t.Fatal("expected fact default confirm mode to be auto")
	}
	if asset.DefaultConfirmMode("sop") != asset.ConfirmManual {
		t.Fatal("expected non-fact default confirm mode to be manual")
	}
}
