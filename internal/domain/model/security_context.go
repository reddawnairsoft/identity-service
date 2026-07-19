package model

// SecurityContext carries the authorization facts resolved for a single update.
// It states what is true, not what may be done; the decision is taken at the
// edge that applies the policy.
type SecurityContext struct {
	Role         Role
	IsRegistered bool
	IsActive     bool
	IsBoundChat  bool
	IsReserved   bool
}
