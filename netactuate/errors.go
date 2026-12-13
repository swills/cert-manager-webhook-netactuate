package netactuate

import "errors"

// ErrHTTPNotOK indicates that the DNS service returned an unsuccessful HTTP status.
var (
	ErrHTTPNotOK      = errors.New("bad http status code")
	ErrDomainNotFound = errors.New("domain not found")
	ErrUnknown        = errors.New("unknown error")
)
