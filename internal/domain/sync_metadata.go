package domain

import "time"

// estructura para los campos de la tabla sync_metadata
type SyncMetadata struct {
	Tabla               *string    `json:"tabla"`
	UltimaActualizacion *time.Time `json:"ultima_actualizacion"`
}

func (SyncMetadata) TableName() string {
	return "sync_metadata"
}
