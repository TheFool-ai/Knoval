package model

type Profile struct {
	Objective string
	Audience  string
	Scope     string
	Redlines  string
}

type ProfilePatch struct {
	Objective *string
	Audience  *string
	Scope     *string
	Redlines  *string
}

func (p *Profile) Apply(patch ProfilePatch) {
	if patch.Objective != nil {
		p.Objective = *patch.Objective
	}
	if patch.Audience != nil {
		p.Audience = *patch.Audience
	}
	if patch.Scope != nil {
		p.Scope = *patch.Scope
	}
	if patch.Redlines != nil {
		p.Redlines = *patch.Redlines
	}
}
