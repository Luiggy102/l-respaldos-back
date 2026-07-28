package controller

import (
	"context"
	"fmt"
	"net/http"

	"github.com/Luiggy102/l-respaldos-back/utils"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SaludoResponse struct {
	Mensaje string `json:"mensaje"`
}

func TestController(conn *pgxpool.Pool) http.HandlerFunc  {
	return func(w http.ResponseWriter, r *http.Request) {
		var(
			mensaje string
			err error
		) 

		err = conn.QueryRow(context.TODO(), "select version()").Scan(&mensaje)
		if err != nil {
			utils.RespondwithJSON(w, http.StatusInternalServerError, SaludoResponse{Mensaje: "Error"} )
		}

		utils.RespondwithJSON(w, http.StatusOK, SaludoResponse{Mensaje: fmt.Sprintf("Hola! %s", mensaje)})
	}
}
