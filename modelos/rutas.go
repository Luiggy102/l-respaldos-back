package modelos

import (
	"time"

	validation "github.com/go-ozzo/ozzo-validation"
)

type Rutas struct {
	Id       int       `json:"id"`
	Ruta     string    `json:"ruta"`
	Alias    *string   `json:"alias"`
	Activo   bool      `json:"activo"`
	Orden    int       `json:"orden"`
	CreadoEn time.Time `json:"creado_en"`
}

type RutasCrear struct {
	Ruta  string `json:"ruta"`
	Alias string `json:"alias"`
	Orden int    `json:"orden"`
}

func (rc RutasCrear) Validate() error {
	return validation.ValidateStruct(&rc,
		validation.Field(&rc.Ruta, validation.Required),
	)
}

type RutasEditar struct {
	Id     int    `json:"id"`
	Ruta   string `json:"ruta"`
	Alias  string `json:"alias"`
	Activo bool   `json:"activo"`
	Orden  int    `json:"orden"`
}

func (re RutasEditar) Validate() error {
	return validation.ValidateStruct(&re,
		validation.Field(&re.Ruta, validation.Required),
	)
}
