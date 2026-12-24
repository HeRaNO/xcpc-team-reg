package berrors

// Berror carries the public code and message returned by the API.
type Berror interface {
	error
	Code() string
	Msg() string
}

type businessError struct {
	code    string
	message string
}

func New(code, message string) Berror {
	return &businessError{code: code, message: message}
}

func (e *businessError) Error() string { return e.message }
func (e *businessError) Code() string  { return e.code }
func (e *businessError) Msg() string   { return e.message }
