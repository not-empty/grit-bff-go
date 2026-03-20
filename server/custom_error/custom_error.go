package customerror

import "fmt"

type CustomError struct {
	StatusCode int
	Message    string
	Details    string
}

func (e *CustomError) Error() string {
	return fmt.Sprintf("Error Code: %d, Message: %s, Details: %s", e.StatusCode, e.Message, e.Details)
}
