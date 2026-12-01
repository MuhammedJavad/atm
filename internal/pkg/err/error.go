package err

type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string      { return e.Message }
func Invalid(message string) error  { return &Error{400, message} }
func NotFound(entity string) error  { return &Error{404, entity + " not found"} }
func Conflict(message string) error { return &Error{409, message} }
func AccessDenied() error           { return &Error{403, "Access denied"} }
func Unauthorized() error           { return &Error{401, "Invalid credentials or session"} }

// DomainError reports a rejected domain operation.
func DomainError(err error) *Error { return &Error{422, err.Error()} }
func InternalError() *Error        { return &Error{500, "An unexpected error occurred."} }
