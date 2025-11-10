package graph

// THIS CODE WILL BE UPDATED WITH SCHEMA CHANGES. PREVIOUS IMPLEMENTATION FOR SCHEMA CHANGES WILL BE KEPT IN THE COMMENT SECTION. IMPLEMENTATION FOR UNCHANGED SCHEMA WILL BE KEPT.

import (
	"qrcode-backend/graph/mutations"
	"qrcode-backend/graph/queries"
)

type Resolver struct{}

// Mutation returns MutationResolver implementation.
func (r *Resolver) Mutation() MutationResolver {
	return &mutations.MutationResolver{}
}

// Query returns QueryResolver implementation.
func (r *Resolver) Query() QueryResolver {
	return &queries.QueryResolver{}
}
