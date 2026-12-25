package apperr

import (
	"errors"
	"testing"
)

func TestWrapPreservesCause(t *testing.T) {
	cause := errors.New("network unavailable")
	err := Wrap("load config", cause)
	if !errors.Is(err, cause) { t.Fatal("wrapped error should preserve cause") }
	var appErr *Error
	if !errors.As(err, &appErr) { t.Fatal("wrapped error should expose apperr.Error") }
	if appErr.Op != "load config" { t.Fatalf("unexpected operation: %q", appErr.Op) }
}

func TestWrapNil(t *testing.T) {
	if Wrap("noop", nil) != nil { t.Fatal("Wrap(nil) should return nil") }
}
