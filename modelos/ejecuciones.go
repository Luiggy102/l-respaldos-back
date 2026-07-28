package modelos

type Ejecuciones struct {
	Id           int    `json:"id"`
	DestinoId    int    `json:"destino_id"`
	IniciadoEn   string `json:"iniciado_en"`
	FinalizadoEn string `json:"finalizado_en"`
	DuracionMs   int    `json:"duracion_ms"`
	Estado       string `json:"estado"`
	DisparadoPor string `json:"disparado_por"`
}

type EjecucionItems struct {
	Id           int    `json:"id"`
	EjecucionId  int    `json:"ejecucion_id"`
	RutaId       int    `json:"ruta_id"`
	Estado       string `json:"estado"`
	Salida       string `json:"salida"`
	ErrorMsg     string `json:"error_msg"`
	IniciadoEn   string `json:"iniciado_en"`
	FinalizadoEn string `json:"finalizado_en"`
	DuracionMs   int    `json:"duracion_ms"`
}
