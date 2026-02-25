package model

// InspectMembershipResult contains the result of membership validation from identity-api
type InspectMembershipResult struct {
	Valid      bool
	Role       int32
	MerchantID string
	LocationID string
}
