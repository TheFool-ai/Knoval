package tree

import "knova/backend/modules/asset"

// Adapter is the skeleton asset.TypeAdapter for the composite "tree" form.
type Adapter struct{}

func NewAdapter() Adapter { return Adapter{} }

func (Adapter) FormType() string                    { return "tree" }
func (Adapter) DefaultConfirmMode() asset.ConfirmMode { return asset.ConfirmManual }
func (Adapter) IndexChannel() asset.IndexChannel    { return asset.ChannelDerived }
func (Adapter) Canonicalize(raw []byte) ([]byte, error) {
	// TODO: implement canonicalization for hierarchical navigation tree.
	return raw, nil
}
func (Adapter) Validate(_ []byte) error {
	// TODO: implement validation for hierarchical navigation tree.
	return nil
}
