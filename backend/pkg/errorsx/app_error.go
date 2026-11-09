package errorsx

// AppError is an error with an HTTP status and a client-safe message.
type AppError struct {
	Status  int
	Message string
}

func (e *AppError) Error() string {
	return e.Message
}
