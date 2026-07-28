package modelos

import (
	"time"

	validation "github.com/go-ozzo/ozzo-validation"
)

type Exclusiones struct {
	Id       int       `json:"id"`
	Patron   string    `json:"patron"`
	Global   bool      `json:"global"`
	CreadoEn time.Time `json:"creado_en"`
}

type ExclusionesCrear struct {
	Patron string `json:"patron"`
	Global bool   `json:"global"`
}

func (ec ExclusionesCrear) Validate() error {
	return validation.ValidateStruct(&ec,
		validation.Field(&ec.Patron, validation.Required),
	)
}

type ExclusionesEditar struct {
	Id     int    `json:"id"`
	Patron string `json:"patron"`
	Global bool   `json:"global"`
}

func (ee ExclusionesEditar) Validate() error {
	return validation.ValidateStruct(&ee,
		validation.Field(&ee.Patron, validation.Required),
	)
}
