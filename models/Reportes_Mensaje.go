package models

import (
	"time"
)

type ReporteMensaje struct {
	IDReporteMensaje int       `json:"id_reporte_mensaje"`
	IDReporte        int       `json:"id_reporte"`
	IDRemitente      int       `json:"id_remitente"`
	Mensaje          string    `json:"mensaje"`
	ArchivoURL       *string   `json:"archivo_url,omitempty"`
	Activo           bool      `json:"activo"`
	CreadoEn         time.Time `json:"creado_en"`
	ActualizadoEn    time.Time `json:"actualizado_en"`
}

