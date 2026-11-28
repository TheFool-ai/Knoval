package entity

import "knova/backend/modules/asset"

// Adapter is the skeleton asset.TypeAdapter for the base "entity" form.
type Adapter struct{}

func NewAdapter() Adapter { return Adapter{} }

func (Adapter) FormType() string                    { return "entity" }
func (Adapter) DefaultConfirmMode() asset.ConfirmMode { return asset.ConfirmManual }
func (Adapter) IndexChannel() asset.IndexChannel    { return asset.ChannelDerived }
func (Adapter) Canonicalize(raw []byte) ([]byte, error) {
	// TODO: implement canonicalization for canonical entity alignment.
	return raw, nil
}
func (Adapter) Validate(_ []byte) error {
	// TODO: implement validation for canonical entity alignment.
	return nil
}
