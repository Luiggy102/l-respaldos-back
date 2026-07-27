package controller

import (
	"net/http"

	"github.com/Luiggy102/l-respaldos-back/utils"
)
type SaludoResponse struct {
	Mensaje string `json:"mensaje"`
}

func TestController() http.HandlerFunc  {
	return func(w http.ResponseWriter, r *http.Request) {
		utils.RespondwithJSON(w, http.StatusOK, SaludoResponse{Mensaje: "Hola desde Api"})
	}
}
