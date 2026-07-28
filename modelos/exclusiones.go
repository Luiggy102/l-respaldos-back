package modelos

type Exclusiones struct {
	Id       int    `json:"id"`
	Patron   string `json:"patron"`
	Global   bool   `json:"global"`
	CreadoEn string `json:"creado_en"`
}
