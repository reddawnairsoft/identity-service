package repository

import "context"

//go:generate mockgen -source=tx.go -destination=mock/tx.go -package=mock

// TxManager runs several writes as one, so that either all of them land or none
// do. The unit of work is named by whoever knows where a business operation
// begins and ends, which is why the boundary is passed in rather than guessed
// at the storage layer.
type TxManager interface {
	// Atomic runs the given work against a roster bound to a single transaction.
	// The work returning an error discards everything it wrote.
	Atomic(ctx context.Context, work func(members MemberRepository) error) error
}
