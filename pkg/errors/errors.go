package errors

import "errors"

var (
	ErrInvalidSteps    = errors.New("invalid steps")
	ErrInvalidWeight   = errors.New("invalid weight")
	ErrInvalidHeight   = errors.New("invalid height")
	ErrInvalidDuration = errors.New("invalid duration")
)
