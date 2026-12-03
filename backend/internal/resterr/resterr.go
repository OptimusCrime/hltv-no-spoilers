// Package resterr defines a typed HTTP error used to carry a status code
// through the render layer.
package resterr

import "errors"

// Resterr is an error paired with the HTTP status it should be answered
// with.
type Resterr struct {
	Err        error
	StatusCode int
}

// New returns a Resterr with the given message and status.
func New(text string, status int) Resterr {
	return Resterr{Err: errors.New(text), StatusCode: status}
}

// FromErr wraps err with a status.
func FromErr(err error, status int) Resterr {
	return Resterr{Err: err, StatusCode: status}
}

func (e Resterr) Error() string { return e.Err.Error() }

func (e Resterr) Unwrap() error { return e.Err }
