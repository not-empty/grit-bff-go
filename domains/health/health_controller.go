package health

import (
	"net/http"

	requesttools "github.com/not-empty/grit-bff/util/request_tools"
)

type HealthController struct {
}

func NewController() *HealthController {
	return &HealthController{}
}

func (c *HealthController) Process(w http.ResponseWriter, r *http.Request) {
	requesttools.ResponseHandler(
		w,
		http.StatusOK,
		map[string]string{"status": "Ok"},
	)
}
