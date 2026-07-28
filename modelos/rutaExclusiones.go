package modelos

import (
	validation "github.com/go-ozzo/ozzo-validation"
)

type RutaExclusiones struct {
	RutaId      int `json:"ruta_id"`
	ExclusionId int `json:"exclusion_id"`
}

type RutaExclusionCrear struct {
	ExclusionId int `json:"exclusion_id"`
}

func (rec RutaExclusionCrear) Validate() error {
	return validation.ValidateStruct(&rec,
		validation.Field(&rec.ExclusionId, validation.Required),
	)
}
