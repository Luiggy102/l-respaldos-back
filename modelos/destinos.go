package modelos

type Destinos struct {
	Id          int    `json:"id"`
	Nombre      string `json:"nombre"`
	Tipo        string `json:"tipo"`
	SshUsuario  string `json:"ssh_usuario"`
	Host        string `json:"host"`
	RutaDestino string `json:"ruta_destino"`
	Activo      bool   `json:"activo"`
	CreadoEn    string `json:"creado_en"`
}
