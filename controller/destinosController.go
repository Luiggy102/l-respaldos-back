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

func GetDestinos(conn *pgxpool.Pool) http.HandlerFunc {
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
			"select id, nombre, tipo, ssh_usuario, host, ruta_destino, activo, creado_en from destinos order by id limit $1 offset $2",
			cantidad, offset,
		)
		if err != nil {
			utils.RespondwithJSON(w, http.StatusInternalServerError, modelos.MensajeResponse{Mensaje: "Error en consulta a db"})
			log.Default().Println(err.Error())
			return
		}
		defer rows.Close()

		destinos := []modelos.Destinos{}
		for rows.Next() {
			var d modelos.Destinos
			err = rows.Scan(&d.Id, &d.Nombre, &d.Tipo, &d.SshUsuario, &d.Host, &d.RutaDestino, &d.Activo, &d.CreadoEn)
			if err != nil {
				utils.RespondwithJSON(w, http.StatusInternalServerError, modelos.MensajeResponse{Mensaje: "Error al leer resultados"})
				log.Default().Println(err.Error())
				return
			}
			destinos = append(destinos, d)
		}

		utils.RespondwithJSON(w, http.StatusOK, destinos)
	}
}

func GetDestinoById(conn *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(mux.Vars(r)["id"])
		if err != nil {
			utils.RespondwithJSON(w, http.StatusBadRequest, modelos.MensajeResponse{Mensaje: "Id inválido"})
			return
		}

		var d modelos.Destinos
		err = conn.QueryRow(context.Background(),
			"select id, nombre, tipo, ssh_usuario, host, ruta_destino, activo, creado_en from destinos where id = $1",
			id,
		).Scan(&d.Id, &d.Nombre, &d.Tipo, &d.SshUsuario, &d.Host, &d.RutaDestino, &d.Activo, &d.CreadoEn)
		if err != nil {
			if err == pgx.ErrNoRows {
				utils.RespondwithJSON(w, http.StatusNotFound, modelos.MensajeResponse{Mensaje: "Destino no encontrado"})
				return
			}
			utils.RespondwithJSON(w, http.StatusInternalServerError, modelos.MensajeResponse{Mensaje: "Error en consulta a db"})
			log.Default().Println(err.Error())
			return
		}

		utils.RespondwithJSON(w, http.StatusOK, d)
	}
}

func CreateDestino(conn *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var err error
		// decodicar json del body
		var req = modelos.DestinosCrear{}

		err = json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			utils.RespondwithJSON(w, http.StatusInternalServerError, modelos.MensajeResponse{Mensaje: "Error en péticion"})
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		err = req.Validate()
		if err != nil {
			utils.RespondwithJSON(w, http.StatusBadRequest, modelos.MensajeResponse{Mensaje: err.Error()})
			return
		}

		// crear en db
		var idCreado int
		err = conn.QueryRow(context.Background(),
			"insert into destinos (nombre,tipo, ssh_usuario,host, ruta_destino) values ($1,$2,$3,$4,$5) returning id",
			req.Nombre, req.Tipo, req.SshUsuario, req.Host, req.RutaDestino,
		).Scan(&idCreado)
		if err != nil {
			utils.RespondwithJSON(w, http.StatusInternalServerError, modelos.MensajeResponse{Mensaje: "Error en guardado en db"})
			log.Default().Println(err.Error())
			return
		}

		utils.RespondwithJSON(w, http.StatusCreated, map[string]int{"id": idCreado})
	}
}

func UpdateDestino(conn *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(mux.Vars(r)["id"])
		if err != nil {
			utils.RespondwithJSON(w, http.StatusBadRequest, modelos.MensajeResponse{Mensaje: "Id inválido"})
			return
		}

		var req = modelos.DestinosEditar{}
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
			"update destinos set nombre=$1, tipo=$2, ssh_usuario=$3, host=$4, ruta_destino=$5, activo=$6 where id=$7",
			req.Nombre, req.Tipo, req.SshUsuario, req.Host, req.RutaDestino, req.Activo, id,
		)
		if err != nil {
			utils.RespondwithJSON(w, http.StatusInternalServerError, modelos.MensajeResponse{Mensaje: "Error en actualización en db"})
			log.Default().Println(err.Error())
			return
		}
		if tag.RowsAffected() == 0 {
			utils.RespondwithJSON(w, http.StatusNotFound, modelos.MensajeResponse{Mensaje: "Destino no encontrado"})
			return
		}

		utils.RespondwithJSON(w, http.StatusOK, modelos.MensajeResponse{Mensaje: "Destino actualizado"})
	}
}

func DeleteDestino(conn *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(mux.Vars(r)["id"])
		if err != nil {
			utils.RespondwithJSON(w, http.StatusBadRequest, modelos.MensajeResponse{Mensaje: "Id inválido"})
			return
		}

		tag, err := conn.Exec(context.Background(), "delete from destinos where id=$1", id)
		if err != nil {
			utils.RespondwithJSON(w, http.StatusInternalServerError, modelos.MensajeResponse{Mensaje: "Error en borrado en db"})
			log.Default().Println(err.Error())
			return
		}
		if tag.RowsAffected() == 0 {
			utils.RespondwithJSON(w, http.StatusNotFound, modelos.MensajeResponse{Mensaje: "Destino no encontrado"})
			return
		}

		utils.RespondwithJSON(w, http.StatusOK, modelos.MensajeResponse{Mensaje: "Destino eliminado"})
	}
}
