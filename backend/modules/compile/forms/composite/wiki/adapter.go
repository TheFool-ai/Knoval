package wiki

import "knova/backend/modules/asset"

// Adapter is the skeleton asset.TypeAdapter for the composite "wiki" form.
type Adapter struct{}

func NewAdapter() Adapter { return Adapter{} }

func (Adapter) FormType() string                    { return "wiki" }
func (Adapter) DefaultConfirmMode() asset.ConfirmMode { return asset.ConfirmManual }
func (Adapter) IndexChannel() asset.IndexChannel    { return asset.ChannelDerived }
func (Adapter) Canonicalize(raw []byte) ([]byte, error) {
	// TODO: implement canonicalization for thematic wiki / comparison tables.
	return raw, nil
}
func (Adapter) Validate(_ []byte) error {
	// TODO: implement validation for thematic wiki / comparison tables.
	return nil
}
