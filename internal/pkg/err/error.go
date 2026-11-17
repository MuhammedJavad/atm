package err

type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string      { return e.Message }
func Invalid(message string) error  { return &Error{400, message} }
func NotFound(entity string) error  { return &Error{404, entity + " not found"} }
func Conflict(message string) error { return &Error{409, message} }

// DomainError reports a rejected domain operation.
func DomainError(err error) *Error { return &Error{422, err.Error()} }
func InternalError() *Error        { return &Error{500, "An unexpected error occurred."} }
