package clicktrackingsvc

type permanentError struct {
	cause error
}

func (e permanentError) Error() string {
	return e.cause.Error()
}

func (e permanentError) Unwrap() error {
	return e.cause
}

func (e permanentError) Permanent() bool {
	return true
}

func InvalidEvent(err error) error {
	return permanentError{cause: err}
}
