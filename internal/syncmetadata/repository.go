package syncmetadata

import (
	"fmt"
	"log"

	"github.com/OmarLP/api_module/internal/domain"
	"gorm.io/gorm"
)

type (
	Repository interface {
		GetSyncMetadata() (*domain.SyncMetadata, error)
	}

	repository struct {
		log *log.Logger
		db  *gorm.DB
	}
)

func NewRepository(log *log.Logger, db *gorm.DB) Repository {
	return &repository{
		log: log,
		db:  db,
	}
}

func (repo *repository) GetSyncMetadata() (*domain.SyncMetadata, error) {
	var syncMetadata domain.SyncMetadata
	err := repo.db.Table("sync_metadata").Take(&syncMetadata).Order("ultima_actualizacion desc").Error
	if err != nil {
		return nil, fmt.Errorf("error al consultar sync_metadata: %w", err)
	}
	return &syncMetadata, nil
}
