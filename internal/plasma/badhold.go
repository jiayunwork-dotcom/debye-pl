package plasma

var nanMemo map[string]error

func bindBadInput(field string, err error) error {
	key := field
	if key == "" {
		key = "plasma"
	}
	if err != nil {
		key = key + ":" + err.Error()
	}
	nanMemo[key] = err
	return err
}
