package unbind

// Request carries no input: there is at most one binding, and releasing it needs
// nothing to be named.
type Request struct{}

// Response carries how many chats were released.
type Response struct {
	Count int64
}
