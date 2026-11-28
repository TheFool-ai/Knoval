package fact

import "knova/backend/modules/asset"

// Adapter is the skeleton asset.TypeAdapter for the base "fact" form (Phase 1 default: auto).
type Adapter struct{}

func NewAdapter() Adapter { return Adapter{} }

func (Adapter) FormType() string                    { return "fact" }
func (Adapter) DefaultConfirmMode() asset.ConfirmMode { return asset.ConfirmAuto }
func (Adapter) IndexChannel() asset.IndexChannel    { return asset.ChannelDerived }
func (Adapter) Canonicalize(raw []byte) ([]byte, error) {
	// TODO: implement canonicalization for atomic facts + verbatim quotes.
	return raw, nil
}
func (Adapter) Validate(_ []byte) error {
	// TODO: implement validation for atomic facts + verbatim quotes.
	return nil
}
