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

func GetRutas(conn *pgxpool.Pool) http.HandlerFunc {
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
			"select id, ruta, alias, activo, orden, creado_en from rutas order by orden, id limit $1 offset $2",
			cantidad, offset,
		)
		if err != nil {
			utils.RespondwithJSON(w, http.StatusInternalServerError, modelos.MensajeResponse{Mensaje: "Error en consulta a db"})
			log.Default().Println(err.Error())
			return
		}
		defer rows.Close()

		rutas := []modelos.Rutas{}
		for rows.Next() {
			var ru modelos.Rutas
			err = rows.Scan(&ru.Id, &ru.Ruta, &ru.Alias, &ru.Activo, &ru.Orden, &ru.CreadoEn)
			if err != nil {
				utils.RespondwithJSON(w, http.StatusInternalServerError, modelos.MensajeResponse{Mensaje: "Error al leer resultados"})
				log.Default().Println(err.Error())
				return
			}
			rutas = append(rutas, ru)
		}

		utils.RespondwithJSON(w, http.StatusOK, rutas)
	}
}

func GetRutaById(conn *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(mux.Vars(r)["id"])
		if err != nil {
			utils.RespondwithJSON(w, http.StatusBadRequest, modelos.MensajeResponse{Mensaje: "Id inválido"})
			return
		}

		var ru modelos.Rutas
		err = conn.QueryRow(context.Background(),
			"select id, ruta, alias, activo, orden, creado_en from rutas where id = $1",
			id,
		).Scan(&ru.Id, &ru.Ruta, &ru.Alias, &ru.Activo, &ru.Orden, &ru.CreadoEn)
		if err != nil {
			if err == pgx.ErrNoRows {
				utils.RespondwithJSON(w, http.StatusNotFound, modelos.MensajeResponse{Mensaje: "Ruta no encontrada"})
				return
			}
			utils.RespondwithJSON(w, http.StatusInternalServerError, modelos.MensajeResponse{Mensaje: "Error en consulta a db"})
			log.Default().Println(err.Error())
			return
		}

		utils.RespondwithJSON(w, http.StatusOK, ru)
	}
}

func CreateRuta(conn *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req = modelos.RutasCrear{}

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
			"insert into rutas (ruta, alias, orden) values ($1,$2,$3) returning id",
			req.Ruta, req.Alias, req.Orden,
		).Scan(&idCreado)
		if err != nil {
			utils.RespondwithJSON(w, http.StatusInternalServerError, modelos.MensajeResponse{Mensaje: "Error en guardado en db"})
			log.Default().Println(err.Error())
			return
		}

		utils.RespondwithJSON(w, http.StatusCreated, map[string]int{"id": idCreado})
	}
}

func UpdateRuta(conn *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(mux.Vars(r)["id"])
		if err != nil {
			utils.RespondwithJSON(w, http.StatusBadRequest, modelos.MensajeResponse{Mensaje: "Id inválido"})
			return
		}

		var req = modelos.RutasEditar{}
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
			"update rutas set ruta=$1, alias=$2, activo=$3, orden=$4 where id=$5",
			req.Ruta, req.Alias, req.Activo, req.Orden, id,
		)
		if err != nil {
			utils.RespondwithJSON(w, http.StatusInternalServerError, modelos.MensajeResponse{Mensaje: "Error en actualización en db"})
			log.Default().Println(err.Error())
			return
		}
		if tag.RowsAffected() == 0 {
			utils.RespondwithJSON(w, http.StatusNotFound, modelos.MensajeResponse{Mensaje: "Ruta no encontrada"})
			return
		}

		utils.RespondwithJSON(w, http.StatusOK, modelos.MensajeResponse{Mensaje: "Ruta actualizada"})
	}
}

func DeleteRuta(conn *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(mux.Vars(r)["id"])
		if err != nil {
			utils.RespondwithJSON(w, http.StatusBadRequest, modelos.MensajeResponse{Mensaje: "Id inválido"})
			return
		}

		tag, err := conn.Exec(context.Background(), "delete from rutas where id=$1", id)
		if err != nil {
			utils.RespondwithJSON(w, http.StatusInternalServerError, modelos.MensajeResponse{Mensaje: "Error en borrado en db"})
			log.Default().Println(err.Error())
			return
		}
		if tag.RowsAffected() == 0 {
			utils.RespondwithJSON(w, http.StatusNotFound, modelos.MensajeResponse{Mensaje: "Ruta no encontrada"})
			return
		}

		utils.RespondwithJSON(w, http.StatusOK, modelos.MensajeResponse{Mensaje: "Ruta eliminada"})
	}
}
