package customerrors

import (
	//"errors"
	"fmt"
)

type CustomError struct {
	Err    string
	Status int
}

func (c *CustomError) Error() string {
	return fmt.Sprintf("%s - Status Code: %d", c.Err, c.Status)
}

func ErrNotFound() error {
	return &CustomError{Err: "Error: Not Found", Status: 404}
}

func ErrBadRequest(message string) error {
	return &CustomError{Err: message, Status: 400}
}

func ErrConflict(message string) error {
	return &CustomError{Err: message, Status: 409}
}

func ErrConstraint(message string) error {
	return &CustomError{Err: message, Status: 400}
}
