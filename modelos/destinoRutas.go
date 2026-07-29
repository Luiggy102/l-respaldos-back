package modelos

import (
	validation "github.com/go-ozzo/ozzo-validation"
)

type DestinoRutas struct {
	DestinoId int `json:"destino_id"`
	RutaId    int `json:"ruta_id"`
}

type DestinoRutaCrear struct {
	RutaId int `json:"ruta_id"`
}

func (drc DestinoRutaCrear) Validate() error {
	return validation.ValidateStruct(&drc,
		validation.Field(&drc.RutaId, validation.Required),
	)
}
