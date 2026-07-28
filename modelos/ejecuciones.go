package modelos

import (
	"time"

	validation "github.com/go-ozzo/ozzo-validation"
)

type Ejecuciones struct {
	Id           int        `json:"id"`
	DestinoId    int        `json:"destino_id"`
	IniciadoEn   time.Time  `json:"iniciado_en"`
	FinalizadoEn *time.Time `json:"finalizado_en"`
	DuracionMs   *int       `json:"duracion_ms"`
	Estado       string     `json:"estado"`
	DisparadoPor string     `json:"disparado_por"`
}

type EjecucionItems struct {
	Id           int        `json:"id"`
	EjecucionId  int        `json:"ejecucion_id"`
	RutaId       int        `json:"ruta_id"`
	Estado       string     `json:"estado"`
	Salida       *string    `json:"salida"`
	ErrorMsg     *string    `json:"error_msg"`
	IniciadoEn   *time.Time `json:"iniciado_en"`
	FinalizadoEn *time.Time `json:"finalizado_en"`
	DuracionMs   *int       `json:"duracion_ms"`
}

type EjecucionDetalle struct {
	Ejecuciones
	Items []EjecucionItems `json:"items"`
}

type EjecucionCrear struct {
	DestinoId    int    `json:"destino_id"`
	DisparadoPor string `json:"disparado_por"`
}

func (ec EjecucionCrear) Validate() error {
	return validation.ValidateStruct(&ec,
		validation.Field(&ec.DestinoId, validation.Required),
		validation.Field(&ec.DisparadoPor, validation.In("manual", "cron", "api")),
	)
}
