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

func GetRutasDeDestino(conn *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		destinoId, err := strconv.Atoi(mux.Vars(r)["id"])
		if err != nil {
			utils.RespondwithJSON(w, http.StatusBadRequest, modelos.MensajeResponse{Mensaje: "Id inválido"})
			return
		}

		rows, err := conn.Query(context.Background(),
			`select r.id, r.ruta, r.alias, r.activo, r.orden, r.creado_en
			 from rutas r
			 join destino_rutas dr on dr.ruta_id = r.id
			 where dr.destino_id = $1
			 order by r.orden, r.id`,
			destinoId,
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

func VincularRutaADestino(conn *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		destinoId, err := strconv.Atoi(mux.Vars(r)["id"])
		if err != nil {
			utils.RespondwithJSON(w, http.StatusBadRequest, modelos.MensajeResponse{Mensaje: "Id inválido"})
			return
		}

		var req = modelos.DestinoRutaCrear{}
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
			"insert into destino_rutas (destino_id, ruta_id) values ($1,$2)",
			destinoId, req.RutaId,
		)
		if err != nil {
			utils.RespondwithJSON(w, http.StatusInternalServerError, modelos.MensajeResponse{Mensaje: "Error en guardado en db"})
			log.Default().Println(err.Error())
			return
		}

		utils.RespondwithJSON(w, http.StatusCreated, modelos.MensajeResponse{Mensaje: "Ruta vinculada"})
	}
}

func DesvincularRutaDeDestino(conn *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		destinoId, err := strconv.Atoi(mux.Vars(r)["id"])
		if err != nil {
			utils.RespondwithJSON(w, http.StatusBadRequest, modelos.MensajeResponse{Mensaje: "Id de destino inválido"})
			return
		}
		rutaId, err := strconv.Atoi(mux.Vars(r)["rutaId"])
		if err != nil {
			utils.RespondwithJSON(w, http.StatusBadRequest, modelos.MensajeResponse{Mensaje: "Id de ruta inválido"})
			return
		}

		tag, err := conn.Exec(context.Background(),
			"delete from destino_rutas where destino_id=$1 and ruta_id=$2",
			destinoId, rutaId,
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

		utils.RespondwithJSON(w, http.StatusOK, modelos.MensajeResponse{Mensaje: "Ruta desvinculada"})
	}
}
