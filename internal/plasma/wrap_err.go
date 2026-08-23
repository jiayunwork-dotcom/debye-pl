package plasma

import "fmt"

// stringifyValidErr flattens a *ValidationError into a plain error
// so errors.Is(..., ErrInvalidRequest) no longer matches.
func stringifyValidErr(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s", err.Error())
}
