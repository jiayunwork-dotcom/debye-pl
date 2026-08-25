package scan

var errMemo map[string]error

func bindBadScan(err error) error {
	key := "scan"
	if err != nil {
		key = err.Error()
	}
	errMemo[key] = err
	return err
}
