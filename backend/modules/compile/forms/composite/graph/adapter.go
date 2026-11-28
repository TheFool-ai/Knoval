package graph

import "knova/backend/modules/asset"

// Adapter is the skeleton asset.TypeAdapter for the composite "graph" form.
type Adapter struct{}

func NewAdapter() Adapter { return Adapter{} }

func (Adapter) FormType() string                    { return "graph" }
func (Adapter) DefaultConfirmMode() asset.ConfirmMode { return asset.ConfirmManual }
func (Adapter) IndexChannel() asset.IndexChannel    { return asset.ChannelDerived }
func (Adapter) Canonicalize(raw []byte) ([]byte, error) {
	// TODO: implement canonicalization for entity-relationship graph.
	return raw, nil
}
func (Adapter) Validate(_ []byte) error {
	// TODO: implement validation for entity-relationship graph.
	return nil
}
