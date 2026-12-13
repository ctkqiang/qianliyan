package utilities

import "errors"

// ErrInterrupted is returned when the operator cancels a long-running command
// (Ctrl-C, SIGTERM, or a context cancellation). app maps it to exit code 130 so
// scripts can distinguish an intentional stop from a failure.
var ErrInterrupted = errors.New("interrupted")
