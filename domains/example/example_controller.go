package example

import (
	"net/http"

	"github.com/not-empty/grit-bff/models"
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
	var exampleRegister models.ExampleRegister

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
	requesttools.Response(w, http.StatusCreated, response, err)
}

func (c *Controller) List(w http.ResponseWriter, r *http.Request) {
	// Get the ID seted by auth middleware in context
	// referenceID := requesttools.GetReferenceID(r.Context())

	response, err := c.service.List(r.Context())
	requesttools.Response(w, http.StatusOK, response, err)
}

func (c *Controller) Get(w http.ResponseWriter, r *http.Request) {
	ID := r.PathValue("id")
	response, err := c.service.Get(r.Context(), ID)
	requesttools.Response(w, http.StatusOK, response, err)
}
