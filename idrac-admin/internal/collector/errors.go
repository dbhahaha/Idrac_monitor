package collector

import "errors"

var (
	ErrNotImplemented = errors.New("operation not implemented")
	ErrUnauthorized   = errors.New("authentication failed")
	ErrUnreachable    = errors.New("host unreachable")
	ErrTimeout        = errors.New("connection timeout")
	ErrUnsupported    = errors.New("protocol not supported")
)
