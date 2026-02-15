package policy

import "errors"

var (
	ErrNilRule       = errors.New("nil rule")
	ErrInvalidResult = errors.New("invalid rule result")
	ErrEmptyRuleName = errors.New("empty rule name")
)
