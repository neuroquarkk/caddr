package errs

import "errors"

var (
	ErrObjectNotFound   = errors.New("object not found")
	ErrInUse            = errors.New("object in use")
	ErrRefAlreadyExists = errors.New("ref already exists")
	ErrRefNotFound      = errors.New("ref not found")
)
