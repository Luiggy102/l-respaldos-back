package controller

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/Luiggy102/l-respaldos-back/modelos"
	"github.com/Luiggy102/l-respaldos-back/utils"
	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type rutaAEjecutar struct {
	Id   int
	Ruta string
}

func GetEjecuciones(conn *pgxpool.Pool) http.HandlerFunc {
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
			"select id, destino_id, iniciado_en, finalizado_en, duracion_ms, estado, disparado_por from ejecuciones order by iniciado_en desc limit $1 offset $2",
			cantidad, offset,
		)
		if err != nil {
			utils.RespondwithJSON(w, http.StatusInternalServerError, modelos.MensajeResponse{Mensaje: "Error en consulta a db"})
			log.Default().Println(err.Error())
			return
		}
		defer rows.Close()

		ejecuciones := []modelos.Ejecuciones{}
		for rows.Next() {
			var e modelos.Ejecuciones
			err = rows.Scan(&e.Id, &e.DestinoId, &e.IniciadoEn, &e.FinalizadoEn, &e.DuracionMs, &e.Estado, &e.DisparadoPor)
			if err != nil {
				utils.RespondwithJSON(w, http.StatusInternalServerError, modelos.MensajeResponse{Mensaje: "Error al leer resultados"})
				log.Default().Println(err.Error())
				return
			}
			ejecuciones = append(ejecuciones, e)
		}

		utils.RespondwithJSON(w, http.StatusOK, ejecuciones)
	}
}

func GetEjecucionById(conn *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(mux.Vars(r)["id"])
		if err != nil {
			utils.RespondwithJSON(w, http.StatusBadRequest, modelos.MensajeResponse{Mensaje: "Id inválido"})
			return
		}

		var detalle modelos.EjecucionDetalle
		err = conn.QueryRow(context.Background(),
			"select id, destino_id, iniciado_en, finalizado_en, duracion_ms, estado, disparado_por from ejecuciones where id = $1",
			id,
		).Scan(&detalle.Id, &detalle.DestinoId, &detalle.IniciadoEn, &detalle.FinalizadoEn, &detalle.DuracionMs, &detalle.Estado, &detalle.DisparadoPor)
		if err != nil {
			if err == pgx.ErrNoRows {
				utils.RespondwithJSON(w, http.StatusNotFound, modelos.MensajeResponse{Mensaje: "Ejecución no encontrada"})
				return
			}
			utils.RespondwithJSON(w, http.StatusInternalServerError, modelos.MensajeResponse{Mensaje: "Error en consulta a db"})
			log.Default().Println(err.Error())
			return
		}

		rows, err := conn.Query(context.Background(),
			"select id, ejecucion_id, ruta_id, estado, salida, error_msg, iniciado_en, finalizado_en, duracion_ms from ejecucion_items where ejecucion_id = $1 order by id",
			id,
		)
		if err != nil {
			utils.RespondwithJSON(w, http.StatusInternalServerError, modelos.MensajeResponse{Mensaje: "Error en consulta a db"})
			log.Default().Println(err.Error())
			return
		}
		defer rows.Close()

		detalle.Items = []modelos.EjecucionItems{}
		for rows.Next() {
			var it modelos.EjecucionItems
			err = rows.Scan(&it.Id, &it.EjecucionId, &it.RutaId, &it.Estado, &it.Salida, &it.ErrorMsg, &it.IniciadoEn, &it.FinalizadoEn, &it.DuracionMs)
			if err != nil {
				utils.RespondwithJSON(w, http.StatusInternalServerError, modelos.MensajeResponse{Mensaje: "Error al leer resultados"})
				log.Default().Println(err.Error())
				return
			}
			detalle.Items = append(detalle.Items, it)
		}

		utils.RespondwithJSON(w, http.StatusOK, detalle)
	}
}

func CreateEjecucion(conn *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req = modelos.EjecucionCrear{}
		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			utils.RespondwithJSON(w, http.StatusInternalServerError, modelos.MensajeResponse{Mensaje: "Error en péticion"})
			return
		}
		if req.DisparadoPor == "" {
			req.DisparadoPor = "manual"
		}

		err = req.Validate()
		if err != nil {
			utils.RespondwithJSON(w, http.StatusBadRequest, modelos.MensajeResponse{Mensaje: err.Error()})
			return
		}

		ctx := context.Background()

		// Destino activo
		var d modelos.Destinos
		err = conn.QueryRow(ctx,
			"select id, nombre, tipo, ssh_usuario, host, ruta_destino, activo, creado_en from destinos where id = $1 and activo = true",
			req.DestinoId,
		).Scan(&d.Id, &d.Nombre, &d.Tipo, &d.SshUsuario, &d.Host, &d.RutaDestino, &d.Activo, &d.CreadoEn)
		if err != nil {
			if err == pgx.ErrNoRows {
				utils.RespondwithJSON(w, http.StatusNotFound, modelos.MensajeResponse{Mensaje: "Destino no encontrado o inactivo"})
				return
			}
			utils.RespondwithJSON(w, http.StatusInternalServerError, modelos.MensajeResponse{Mensaje: "Error en consulta a db"})
			log.Default().Println(err.Error())
			return
		}

		// Rutas activas vinculadas al destino
		rows, err := conn.Query(ctx,
			`select r.id, r.ruta
			   from rutas r
			   join destino_rutas dr on dr.ruta_id = r.id
			  where dr.destino_id = $1 and r.activo = true
			  order by r.orden, r.id`,
			req.DestinoId,
		)
		if err != nil {
			utils.RespondwithJSON(w, http.StatusInternalServerError, modelos.MensajeResponse{Mensaje: "Error en consulta a db"})
			log.Default().Println(err.Error())
			return
		}
		rutas := []rutaAEjecutar{}
		for rows.Next() {
			var ru rutaAEjecutar
			if err = rows.Scan(&ru.Id, &ru.Ruta); err != nil {
				rows.Close()
				utils.RespondwithJSON(w, http.StatusInternalServerError, modelos.MensajeResponse{Mensaje: "Error al leer resultados"})
				log.Default().Println(err.Error())
				return
			}
			rutas = append(rutas, ru)
		}
		rows.Close()

		if len(rutas) == 0 {
			utils.RespondwithJSON(w, http.StatusBadRequest, modelos.MensajeResponse{Mensaje: "El destino no tiene rutas activas vinculadas"})
			return
		}

		// Crear ejecución
		var ejecucionId int
		err = conn.QueryRow(ctx,
			"insert into ejecuciones (destino_id, disparado_por) values ($1,$2) returning id",
			req.DestinoId, req.DisparadoPor,
		).Scan(&ejecucionId)
		if err != nil {
			utils.RespondwithJSON(w, http.StatusInternalServerError, modelos.MensajeResponse{Mensaje: "Error en guardado en db"})
			log.Default().Println(err.Error())
			return
		}

		// Crear un item pendiente por ruta
		for _, ru := range rutas {
			_, err = conn.Exec(ctx,
				"insert into ejecucion_items (ejecucion_id, ruta_id) values ($1,$2)",
				ejecucionId, ru.Id,
			)
			if err != nil {
				utils.RespondwithJSON(w, http.StatusInternalServerError, modelos.MensajeResponse{Mensaje: "Error en guardado en db"})
				log.Default().Println(err.Error())
				return
			}
		}

		go ejecutarRespaldo(conn, ejecucionId, d, rutas)

		utils.RespondwithJSON(w, http.StatusAccepted, map[string]int{"id": ejecucionId})
	}
}

// ejecutarRespaldo corre en background: respalda cada ruta en paralelo y
// registra el resultado de cada una, luego cierra la ejecución.
func ejecutarRespaldo(conn *pgxpool.Pool, ejecucionId int, d modelos.Destinos, rutas []rutaAEjecutar) {
	ctx := context.Background()
	inicio := time.Now()
	esUsb := d.Tipo == "usb"

	var destino string
	if esUsb {
		destino = *d.RutaDestino
	} else {
		destino = *d.SshUsuario + "@" + *d.Host
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	huboExito := false
	huboError := false

	for _, ru := range rutas {
		wg.Add(1)
		go func(ru rutaAEjecutar) {
			defer wg.Done()
			defer func() {
				if p := recover(); p != nil {
					log.Printf("panic al respaldar ruta %d: %v", ru.Id, p)
					marcarItemError(conn, ejecucionId, ru.Id, "panic durante el respaldo")
					mu.Lock()
					huboError = true
					mu.Unlock()
				}
			}()

			_, err := conn.Exec(ctx,
				"update ejecucion_items set estado='en_progreso', iniciado_en=now() where ejecucion_id=$1 and ruta_id=$2",
				ejecucionId, ru.Id,
			)
			if err != nil {
				log.Default().Println(err.Error())
			}

			exclusiones := exclusionesDeRuta(conn, ru.Id)

			itemInicio := time.Now()
			resultado := utils.Respaldar(ru.Ruta, destino, esUsb, exclusiones)
			duracionMs := int(time.Since(itemInicio).Milliseconds())

			estado := "ok"
			var errorMsg *string
			if resultado.Err != nil {
				estado = "error"
				msg := resultado.Err.Error()
				errorMsg = &msg
			}

			_, err = conn.Exec(ctx,
				"update ejecucion_items set estado=$1, salida=$2, error_msg=$3, finalizado_en=now(), duracion_ms=$4 where ejecucion_id=$5 and ruta_id=$6",
				estado, resultado.Salida, errorMsg, duracionMs, ejecucionId, ru.Id,
			)
			if err != nil {
				log.Default().Println(err.Error())
			}

			mu.Lock()
			if estado == "ok" {
				huboExito = true
			} else {
				huboError = true
			}
			mu.Unlock()
		}(ru)
	}

	wg.Wait()

	estadoFinal := "exito"
	switch {
	case huboExito && huboError:
		estadoFinal = "parcial"
	case huboError && !huboExito:
		estadoFinal = "error"
	}

	duracionMs := int(time.Since(inicio).Milliseconds())
	_, err := conn.Exec(ctx,
		"update ejecuciones set estado=$1, finalizado_en=now(), duracion_ms=$2 where id=$3",
		estadoFinal, duracionMs, ejecucionId,
	)
	if err != nil {
		log.Default().Println(err.Error())
	}
}

func marcarItemError(conn *pgxpool.Pool, ejecucionId, rutaId int, mensaje string) {
	_, err := conn.Exec(context.Background(),
		"update ejecucion_items set estado='error', error_msg=$1, finalizado_en=now() where ejecucion_id=$2 and ruta_id=$3",
		mensaje, ejecucionId, rutaId,
	)
	if err != nil {
		log.Default().Println(err.Error())
	}
}

// exclusionesDeRuta devuelve los patrones globales más los específicos de la ruta.
func exclusionesDeRuta(conn *pgxpool.Pool, rutaId int) []string {
	rows, err := conn.Query(context.Background(),
		`select patron from exclusiones where global = true
		 union
		 select e.patron from exclusiones e
		   join ruta_exclusiones re on re.exclusion_id = e.id
		  where re.ruta_id = $1`,
		rutaId,
	)
	if err != nil {
		log.Default().Println(err.Error())
		return nil
	}
	defer rows.Close()

	exclusiones := []string{}
	for rows.Next() {
		var patron string
		if err = rows.Scan(&patron); err != nil {
			log.Default().Println(err.Error())
			continue
		}
		exclusiones = append(exclusiones, patron)
	}
	return exclusiones
}
