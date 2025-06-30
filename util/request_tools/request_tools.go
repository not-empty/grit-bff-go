package requesttools

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate

func ValidateData[T any](requestBody io.ReadCloser, data *T) error {
	defer requestBody.Close()

	if data == nil {
		return fmt.Errorf("data cannot be nil")
	}

	if validate == nil {
		validate = validator.New(validator.WithRequiredStructEnabled())
	}

	decoder := json.NewDecoder(requestBody)
	err := decoder.Decode(data)

	if err != nil {
		return err
	}

	return validate.Struct(data)
}

func ResponseHandler(w http.ResponseWriter, statusCode int, content any) {
	if statusCode <= 299 {
		successResponseEncoded, err := json.Marshal(content)
		if err != nil {
			execResponse(w, 500, []byte(`{"message":"Internal Error"}`))
			return
		}
		execResponse(w, statusCode, successResponseEncoded)
		return
	}

	var responseStructure struct {
		Message any `json:"message"`
	}

	responseStructure.Message = content
	responseEncoded, err := json.Marshal(responseStructure)

	if err != nil {
		execResponse(w, 500, []byte(`{"message":"Internal Error"}`))
		return
	}

	execResponse(w, statusCode, responseEncoded)
}

func execResponse(w http.ResponseWriter, statusCode int, content []byte) {
	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(statusCode)
	w.Write(content)
}
