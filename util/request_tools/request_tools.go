package requesttools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/not-empty/grit-bff/middleware"
	customerror "github.com/not-empty/grit-bff/server/custom_error"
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

func Response(w http.ResponseWriter, statusCode int, content any, err error) {
	if err == nil && statusCode <= 299 {
		successResponseEncoded, err := json.Marshal(content)
		if err != nil {
			execResponse(w, 500, []byte(`{"message":"Internal Error"}`))
			return
		}
		execResponse(w, statusCode, successResponseEncoded)
		return
	}

	if customErr, ok := err.(*customerror.CustomError); ok {
		ResponseCustomError(w, customErr)
		return
	}

	execResponse(w, 500, []byte(`{"message":"Internal Error"}`))
}

func ResponseCustomError(w http.ResponseWriter, customErr *customerror.CustomError) {
	var responseStructure struct {
		Message any `json:"message"`
	}

	responseStructure.Message = customErr.Message
	responseEncoded, err := json.Marshal(responseStructure)

	if err == nil {
		execResponse(w, customErr.StatusCode, responseEncoded)
		return
	}

	execResponse(w, 500, []byte(`{"message":"Internal Error"}`))
}

func execResponse(w http.ResponseWriter, statusCode int, content []byte) {
	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(statusCode)
	w.Write(content)
}

func GetReferenceID(ctx context.Context) string {
	return ctx.Value(middleware.ContextKey{}).(middleware.ContextKey).ReferenceID
}
