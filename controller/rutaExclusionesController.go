package controller

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/Luiggy102/l-respaldos-back/modelos"
	"github.com/Luiggy102/l-respaldos-back/utils"
	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5/pgxpool"
)

func GetExclusionesDeRuta(conn *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rutaId, err := strconv.Atoi(mux.Vars(r)["id"])
		if err != nil {
			utils.RespondwithJSON(w, http.StatusBadRequest, modelos.MensajeResponse{Mensaje: "Id inválido"})
			return
		}

		rows, err := conn.Query(context.Background(),
			`select e.id, e.patron, e.global, e.creado_en
			 from exclusiones e
			 join ruta_exclusiones re on re.exclusion_id = e.id
			 where re.ruta_id = $1
			 order by e.id`,
			rutaId,
		)
		if err != nil {
			utils.RespondwithJSON(w, http.StatusInternalServerError, modelos.MensajeResponse{Mensaje: "Error en consulta a db"})
			log.Default().Println(err.Error())
			return
		}
		defer rows.Close()

		exclusiones := []modelos.Exclusiones{}
		for rows.Next() {
			var ex modelos.Exclusiones
			err = rows.Scan(&ex.Id, &ex.Patron, &ex.Global, &ex.CreadoEn)
			if err != nil {
				utils.RespondwithJSON(w, http.StatusInternalServerError, modelos.MensajeResponse{Mensaje: "Error al leer resultados"})
				log.Default().Println(err.Error())
				return
			}
			exclusiones = append(exclusiones, ex)
		}

		utils.RespondwithJSON(w, http.StatusOK, exclusiones)
	}
}

func VincularExclusionARuta(conn *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rutaId, err := strconv.Atoi(mux.Vars(r)["id"])
		if err != nil {
			utils.RespondwithJSON(w, http.StatusBadRequest, modelos.MensajeResponse{Mensaje: "Id inválido"})
			return
		}

		var req = modelos.RutaExclusionCrear{}
		err = json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			utils.RespondwithJSON(w, http.StatusInternalServerError, modelos.MensajeResponse{Mensaje: "Error en péticion"})
			return
		}

		err = req.Validate()
		if err != nil {
			utils.RespondwithJSON(w, http.StatusBadRequest, modelos.MensajeResponse{Mensaje: err.Error()})
			return
		}

		_, err = conn.Exec(context.Background(),
			"insert into ruta_exclusiones (ruta_id, exclusion_id) values ($1,$2)",
			rutaId, req.ExclusionId,
		)
		if err != nil {
			utils.RespondwithJSON(w, http.StatusInternalServerError, modelos.MensajeResponse{Mensaje: "Error en guardado en db"})
			log.Default().Println(err.Error())
			return
		}

		utils.RespondwithJSON(w, http.StatusCreated, modelos.MensajeResponse{Mensaje: "Exclusión vinculada"})
	}
}

func DesvincularExclusionDeRuta(conn *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rutaId, err := strconv.Atoi(mux.Vars(r)["id"])
		if err != nil {
			utils.RespondwithJSON(w, http.StatusBadRequest, modelos.MensajeResponse{Mensaje: "Id de ruta inválido"})
			return
		}
		exclusionId, err := strconv.Atoi(mux.Vars(r)["exclusionId"])
		if err != nil {
			utils.RespondwithJSON(w, http.StatusBadRequest, modelos.MensajeResponse{Mensaje: "Id de exclusión inválido"})
			return
		}

		tag, err := conn.Exec(context.Background(),
			"delete from ruta_exclusiones where ruta_id=$1 and exclusion_id=$2",
			rutaId, exclusionId,
		)
		if err != nil {
			utils.RespondwithJSON(w, http.StatusInternalServerError, modelos.MensajeResponse{Mensaje: "Error en borrado en db"})
			log.Default().Println(err.Error())
			return
		}
		if tag.RowsAffected() == 0 {
			utils.RespondwithJSON(w, http.StatusNotFound, modelos.MensajeResponse{Mensaje: "Vínculo no encontrado"})
			return
		}

		utils.RespondwithJSON(w, http.StatusOK, modelos.MensajeResponse{Mensaje: "Exclusión desvinculada"})
	}
}
