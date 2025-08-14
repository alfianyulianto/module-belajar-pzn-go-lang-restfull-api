package exception

type NotFoundError struct {
	Error string
}

func NewNotFoundError(error string) NotFoundError {
	return NotFoundError{Error: error}
}

// bisa seperti ini
//type NotFoundError struct {
//	Message string
//}
//
//func (n NotFoundError) Error() string {
//	return n.Error()
//}
