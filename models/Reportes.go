package soporte

import (
	"time"
)

type Reporte struct {
	IDReporte       int       `db:"id_reportes"        json:"id_reporte"`
	IDUsuario       int       `db:"id_usuarios"        json:"id_usuario"`
	IDTipoReporte   int       `db:"id_tipo_reporte"    json:"id_tipo_reporte"`
	Descripcion     string    `db:"descripcion"        json:"descripcion"`
	ArchivoURL      *string   `db:"archivo_url"        json:"archivo_url,omitempty"`
	IDEstadoReporte int       `db:"id_estado_reporte"  json:"id_estado_reporte"`
	Activo          bool      `db:"activo"             json:"activo"`
	CreadoEn        time.Time `db:"creado_en"          json:"creado_en"`
	ActualizadoEn   time.Time `db:"actualizado_en"     json:"actualizado_en"`
}
