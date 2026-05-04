package models

import (
	"time"
)


type Reporte struct {
	IDReporte   int       `json:"id_reporte"`
	IDUsuario   int       `json:"id_usuario"`
	IDTipo      int       `json:"id_tipo"`     
	Descripcion string    `json:"descripcion"`
	ArchivoURL  *string   `json:"archivo_url,omitempty"`
	IDEstado    int       `json:"id_estado"`   
	Activo      bool      `json:"activo"`
	CreadoEn    time.Time `json:"creado_en"`
	ActualizadoEn time.Time `json:"actualizado_en"`
}
