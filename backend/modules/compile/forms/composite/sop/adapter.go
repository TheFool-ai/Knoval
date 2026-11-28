package sop

import "knova/backend/modules/asset"

// Adapter is the skeleton asset.TypeAdapter for the composite "sop" form.
type Adapter struct{}

func NewAdapter() Adapter { return Adapter{} }

func (Adapter) FormType() string                    { return "sop" }
func (Adapter) DefaultConfirmMode() asset.ConfirmMode { return asset.ConfirmManual }
func (Adapter) IndexChannel() asset.IndexChannel    { return asset.ChannelDerived }
func (Adapter) Canonicalize(raw []byte) ([]byte, error) {
	// TODO: implement canonicalization for executable SOP / decision cards.
	return raw, nil
}
func (Adapter) Validate(_ []byte) error {
	// TODO: implement validation for executable SOP / decision cards.
	return nil
}
