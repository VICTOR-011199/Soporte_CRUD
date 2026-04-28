package soporte

import (
	"time"
)

type ReporteMensaje struct {
	IDReporteMensaje int       `db:"id_reporte_mensajes" json:"id_reporte_mensaje"`
	IDReporte        int       `db:"id_reportes"         json:"id_reporte"`
	IDRemitente      int       `db:"id_remitente"        json:"id_remitente"`
	Mensaje          string    `db:"mensaje"             json:"mensaje"`
	ArchivoURL       *string   `db:"archivo_url"         json:"archivo_url,omitempty"`
	Activo           bool      `db:"activo"              json:"activo"`
	CreadoEn         time.Time `db:"creado_en"           json:"creado_en"`
	ActualizadoEn    time.Time `db:"actualizado_en"      json:"actualizado_en"`
}

