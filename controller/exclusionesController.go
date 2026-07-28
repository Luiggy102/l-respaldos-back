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
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func GetExclusiones(conn *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pagina, err := strconv.Atoi(r.URL.Query().Get("pagina"))
		if err != nil || pagina < 1 {
			pagina = 1
		}
		cantidad, err := strconv.Atoi(r.URL.Query().Get("cantidad"))
		if err != nil || cantidad < 1 {
			cantidad = 20
		}
		offset := (pagina - 1) * cantidad

		rows, err := conn.Query(context.Background(),
			"select id, patron, global, creado_en from exclusiones order by id limit $1 offset $2",
			cantidad, offset,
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

func GetExclusionById(conn *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(mux.Vars(r)["id"])
		if err != nil {
			utils.RespondwithJSON(w, http.StatusBadRequest, modelos.MensajeResponse{Mensaje: "Id inválido"})
			return
		}

		var ex modelos.Exclusiones
		err = conn.QueryRow(context.Background(),
			"select id, patron, global, creado_en from exclusiones where id = $1",
			id,
		).Scan(&ex.Id, &ex.Patron, &ex.Global, &ex.CreadoEn)
		if err != nil {
			if err == pgx.ErrNoRows {
				utils.RespondwithJSON(w, http.StatusNotFound, modelos.MensajeResponse{Mensaje: "Exclusión no encontrada"})
				return
			}
			utils.RespondwithJSON(w, http.StatusInternalServerError, modelos.MensajeResponse{Mensaje: "Error en consulta a db"})
			log.Default().Println(err.Error())
			return
		}

		utils.RespondwithJSON(w, http.StatusOK, ex)
	}
}

func CreateExclusion(conn *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req = modelos.ExclusionesCrear{}

		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			utils.RespondwithJSON(w, http.StatusInternalServerError, modelos.MensajeResponse{Mensaje: "Error en péticion"})
			return
		}

		err = req.Validate()
		if err != nil {
			utils.RespondwithJSON(w, http.StatusBadRequest, modelos.MensajeResponse{Mensaje: err.Error()})
			return
		}

		var idCreado int
		err = conn.QueryRow(context.Background(),
			"insert into exclusiones (patron, global) values ($1,$2) returning id",
			req.Patron, req.Global,
		).Scan(&idCreado)
		if err != nil {
			utils.RespondwithJSON(w, http.StatusInternalServerError, modelos.MensajeResponse{Mensaje: "Error en guardado en db"})
			log.Default().Println(err.Error())
			return
		}

		utils.RespondwithJSON(w, http.StatusCreated, map[string]int{"id": idCreado})
	}
}

func UpdateExclusion(conn *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(mux.Vars(r)["id"])
		if err != nil {
			utils.RespondwithJSON(w, http.StatusBadRequest, modelos.MensajeResponse{Mensaje: "Id inválido"})
			return
		}

		var req = modelos.ExclusionesEditar{}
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

		tag, err := conn.Exec(context.Background(),
			"update exclusiones set patron=$1, global=$2 where id=$3",
			req.Patron, req.Global, id,
		)
		if err != nil {
			utils.RespondwithJSON(w, http.StatusInternalServerError, modelos.MensajeResponse{Mensaje: "Error en actualización en db"})
			log.Default().Println(err.Error())
			return
		}
		if tag.RowsAffected() == 0 {
			utils.RespondwithJSON(w, http.StatusNotFound, modelos.MensajeResponse{Mensaje: "Exclusión no encontrada"})
			return
		}

		utils.RespondwithJSON(w, http.StatusOK, modelos.MensajeResponse{Mensaje: "Exclusión actualizada"})
	}
}

func DeleteExclusion(conn *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(mux.Vars(r)["id"])
		if err != nil {
			utils.RespondwithJSON(w, http.StatusBadRequest, modelos.MensajeResponse{Mensaje: "Id inválido"})
			return
		}

		tag, err := conn.Exec(context.Background(), "delete from exclusiones where id=$1", id)
		if err != nil {
			utils.RespondwithJSON(w, http.StatusInternalServerError, modelos.MensajeResponse{Mensaje: "Error en borrado en db"})
			log.Default().Println(err.Error())
			return
		}
		if tag.RowsAffected() == 0 {
			utils.RespondwithJSON(w, http.StatusNotFound, modelos.MensajeResponse{Mensaje: "Exclusión no encontrada"})
			return
		}

		utils.RespondwithJSON(w, http.StatusOK, modelos.MensajeResponse{Mensaje: "Exclusión eliminada"})
	}
}
