package modelos

type Rutas struct {
	Id       int    `json:"id"`
	Ruta     string `json:"ruta"`
	Alias    string `json:"alias"`
	Activo   bool   `json:"activo"`
	Orden    int    `json:"orden"`
	CreadoEn string `json:"creado_en"`
}
