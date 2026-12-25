package apperr

import "fmt"

// Error adds operation context while preserving the underlying error.
type Error struct {
	Op  string
	Err error
}

func (e *Error) Error() string { return fmt.Sprintf("%s: %v", e.Op, e.Err) }
func (e *Error) Unwrap() error { return e.Err }

// Wrap adds context to err. It returns nil when err is nil.
func Wrap(op string, err error) error {
	if err == nil { return nil }
	return &Error{Op: op, Err: err}
}
