package anchor

import "knova/backend/modules/asset"

// Adapter is the skeleton asset.TypeAdapter for the base "anchor" form (source channel).
type Adapter struct{}

func NewAdapter() Adapter { return Adapter{} }

func (Adapter) FormType() string                    { return "anchor" }
func (Adapter) DefaultConfirmMode() asset.ConfirmMode { return asset.ConfirmManual }
func (Adapter) IndexChannel() asset.IndexChannel    { return asset.ChannelSource }
func (Adapter) Canonicalize(raw []byte) ([]byte, error) {
	// TODO: implement canonicalization for reading-order anchors.
	return raw, nil
}
func (Adapter) Validate(_ []byte) error {
	// TODO: implement validation for reading-order anchors.
	return nil
}
