package deactivate_all

// Request carries no input: the act applies to the whole roster, and the owner
// spared is named in trusted configuration rather than in the request.
type Request struct{}

// Response carries how many members left the roster.
type Response struct {
	Count int64
}
