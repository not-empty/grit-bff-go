package requesttools_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	requesttools "github.com/not-empty/grit-bff/util/request_tools"
)

type SampleStruct struct {
	Name string `json:"name" validate:"required"`
	Age  int    `json:"age" validate:"gte=0"`
}

func TestValidateDate_ValidInput(t *testing.T) {
	jsonStr := `{"name":"John","age":30}`
	body := io.NopCloser(strings.NewReader(jsonStr))

	var input SampleStruct
	data, err := requesttools.ValidateDate(body, input)

	if err != nil {
		t.Errorf("Validate returned error %s", err.Error())
	}

	if data.Name != "John" {
		t.Errorf("Expeted field name to be John and got: %s", data.Name)
	}

	if data.Age != 30 {
		t.Errorf("Expeted field age to be 30 and got: %d", data.Age)
	}
}

func TestValidateDate_InvalidInput(t *testing.T) {
	jsonStr := `{"name":"","age":30`
	body := io.NopCloser(strings.NewReader(jsonStr))

	var input SampleStruct
	_, err := requesttools.ValidateDate(body, input)

	if err == nil {
		t.Error("Expected an error but got none")
	}
}

func TestResponseHandler_Success(t *testing.T) {
	rr := httptest.NewRecorder()
	content := map[string]string{"message": "ok"}

	requesttools.ResponseHandler(rr, http.StatusOK, content)

	if http.StatusOK != rr.Code {
		t.Errorf("Expected status to be 200 but got: %d", rr.Code)
	}

	contain := strings.Contains(rr.Body.String(), `"message":"ok"`)
	if !contain {
		t.Errorf("Response message not contain ok but have: %s", rr.Body.String())
	}
}

func TestResponseHandler_Error(t *testing.T) {
	rr := httptest.NewRecorder()
	content := "Not Found"

	requesttools.ResponseHandler(rr, http.StatusNotFound, content)

	if http.StatusNotFound != rr.Code {
		t.Errorf("Expected status to be 404 but got: %d", rr.Code)
	}

	contain := strings.Contains(rr.Body.String(), `"message":"Not Found"`)
	if !contain {
		t.Errorf("Response message not contain Not Found but have: %s", rr.Body.String())
	}
}

func TestResponseHandler_InternalError(t *testing.T) {
	rr := httptest.NewRecorder()

	// channel não é serializável em JSON
	content := make(chan int)

	requesttools.ResponseHandler(rr, http.StatusOK, content)

	if http.StatusInternalServerError != rr.Code {
		t.Errorf("Expected status to be 500 but got: %d", rr.Code)
	}

	contain := strings.Contains(rr.Body.String(), `Internal Error`)
	if !contain {
		t.Errorf("Response message not contain 'Internal Error' but have: %s", rr.Body.String())
	}
}

func TestResponseHandler_InternalErrorInMarshal(t *testing.T) {
	rr := httptest.NewRecorder()

	// channel não é serializável em JSON
	content := make(chan int)

	requesttools.ResponseHandler(rr, http.StatusBadRequest, content)

	if http.StatusInternalServerError != rr.Code {
		t.Errorf("Expected status to be 500 but got: %d", rr.Code)
	}

	contain := strings.Contains(rr.Body.String(), `Internal Error`)
	if !contain {
		t.Errorf("Response message not contain 'Internal Error' but have: %s", rr.Body.String())
	}
}
