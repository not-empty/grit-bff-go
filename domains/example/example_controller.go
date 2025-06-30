package example

import (
	"net/http"

	requesttools "github.com/not-empty/grit-bff/util/request_tools"
)

type Controller struct {
	service ServiceInterface
}

func NewController(service ServiceInterface) *Controller {
	return &Controller{
		service: service,
	}
}

func (c *Controller) Register(w http.ResponseWriter, r *http.Request) {
	var exampleRegister ExampleRegister

	err := requesttools.ValidateData(r.Body, &exampleRegister)
	if err != nil {
		requesttools.ResponseHandler(
			w,
			http.StatusUnprocessableEntity,
			"Invalid payload",
		)
		return
	}

	response, err := c.service.Add(r.Context(), exampleRegister)
	if err != nil {
		requesttools.ResponseHandler(
			w,
			http.StatusInternalServerError,
			"Internal error",
		)
		return
	}

	requesttools.ResponseHandler(w, http.StatusCreated, response)
}

func (c *Controller) List(w http.ResponseWriter, r *http.Request) {
	response, err := c.service.List(r.Context())

	if err != nil {
		requesttools.ResponseHandler(
			w,
			http.StatusInternalServerError,
			"Internal error",
		)
		return
	}

	requesttools.ResponseHandler(
		w,
		http.StatusOK,
		response,
	)
}
