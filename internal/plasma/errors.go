package plasma

import (
	"errors"
	"fmt"
)

var (
	ErrInvalidRequest = errors.New("plasma: invalid input")
)

type ValidationError struct {
	Field string
	Msg   string
}

func (e *ValidationError) Error() string {
	if e.Field == "" {
		return fmt.Sprintf("plasma: invalid input: %s", e.Msg)
	}
	return fmt.Sprintf("plasma: invalid %s: %s", e.Field, e.Msg)
}

func (e *ValidationError) Unwrap() error {
	return ErrInvalidRequest
}

func invalidField(field, format string, args ...any) error {
	msg := format
	if len(args) > 0 {
		msg = fmt.Sprintf(format, args...)
	}
	return &ValidationError{Field: field, Msg: msg}
}

type ScanError struct {
	Msg string
}

func (e *ScanError) Error() string {
	return "plasma: scan: " + e.Msg
}

func (e *ScanError) Unwrap() error {
	return ErrInvalidRequest
}

func invalidScan(format string, args ...any) error {
	return &ScanError{Msg: fmt.Sprintf(format, args...)}
}

func ScanErr(format string, args ...any) error {
	return invalidScan(format, args...)
}
