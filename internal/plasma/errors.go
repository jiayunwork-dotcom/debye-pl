package plasma

import (
	"errors"
	"fmt"
)

// Error sentinels returned by the validation entry points. The HTTP
// layer maps them onto JSON error bodies without losing the message.
var (
	// ErrInvalidRequest is wrapped by every validation failure so
	// callers can recognise a bad-input problem vs a computation
	// problem with a single errors.Is check.
	ErrInvalidRequest = errors.New("plasma: invalid input")
)

// ValidationError carries the offending field name together with the
// human readable message. The field is useful for API clients that
// want to highlight the bad control.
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

// invalidField builds a *ValidationError for a named field. The
// message may contain formatting verbs applied to the trailing args.
func invalidField(field, format string, args ...any) error {
	msg := format
	if len(args) > 0 {
		msg = fmt.Sprintf(format, args...)
	}
	return &ValidationError{Field: field, Msg: msg}
}

// ScanError reports a density-scan configuration problem. It is
// returned by the scan package but defined here so that the API layer
// can recognise every input problem through a single sentinel.
type ScanError struct {
	Msg string
}

func (e *ScanError) Error() string {
	return "plasma: scan: " + e.Msg
}

func (e *ScanError) Unwrap() error {
	return ErrInvalidRequest
}

// invalidScan builds a *ScanError with the given message.
func invalidScan(format string, args ...any) error {
	return &ScanError{Msg: fmt.Sprintf(format, args...)}
}

// ScanErr builds a scan configuration error. It is the exported
// constructor used by the scan package so every scan failure unwraps
// to ErrInvalidRequest at the API boundary.
func ScanErr(format string, args ...any) error {
	return invalidScan(format, args...)
}
