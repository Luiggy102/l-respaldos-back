package modelos

import (
	"time"

	validation "github.com/go-ozzo/ozzo-validation"
)

type Destinos struct {
	Id          int       `json:"id"`
	Nombre      string    `json:"nombre"`
	Tipo        string    `json:"tipo"`
	SshUsuario  *string   `json:"ssh_usuario"`
	Host        *string   `json:"host"`
	RutaDestino *string   `json:"ruta_destino"`
	Activo      bool      `json:"activo"`
	CreadoEn    time.Time `json:"creado_en"`
}

type DestinosCrear struct {
	Nombre      string `json:"nombre"`
	Tipo        string `json:"tipo"`
	SshUsuario  string `json:"ssh_usuario"`
	Host        string `json:"host"`
	RutaDestino string `json:"ruta_destino"`
}

func (dc DestinosCrear) Validate() error {
	return validation.ValidateStruct(&dc,
		validation.Field(&dc.Nombre, validation.Required),
		validation.Field(&dc.Tipo, validation.Required),
		validation.Field(&dc.SshUsuario, validation.Required),
		validation.Field(&dc.Host, validation.Required),
		validation.Field(&dc.RutaDestino, validation.Required),
	)
}

type DestinosEditar struct {
	Id          int    `json:"id"`
	Nombre      string `json:"nombre"`
	Tipo        string `json:"tipo"`
	SshUsuario  string `json:"ssh_usuario"`
	Host        string `json:"host"`
	RutaDestino string `json:"ruta_destino"`
	Activo      bool   `json:"activo"`
}

func (de DestinosEditar) Validate() error {
	return validation.ValidateStruct(&de,
		validation.Field(&de.Nombre, validation.Required),
		validation.Field(&de.Tipo, validation.Required),
		validation.Field(&de.SshUsuario, validation.Required),
		validation.Field(&de.Host, validation.Required),
		validation.Field(&de.RutaDestino, validation.Required),
		validation.Field(&de.Activo, validation.Required),
	)
}
