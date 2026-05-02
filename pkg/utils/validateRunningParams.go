package utils

import (
	"time"

	"github.com/Yandex-Practicum/tracker/pkg/errors"
)

func ValidateRunningParams(steps int, weight, height float64, duration time.Duration) error {
	if steps <= 0 {
		return errors.ErrInvalidSteps
	}
	if weight <= 0 {
		return errors.ErrInvalidWeight
	}
	if height <= 0 {
		return errors.ErrInvalidHeight
	}
	if duration <= 0 {
		return errors.ErrInvalidDuration
	}
	return nil
}
