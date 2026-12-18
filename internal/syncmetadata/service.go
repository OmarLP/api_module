package syncmetadata

import (
	"log"

	"github.com/OmarLP/api_module/internal/domain"
)

type (
	Service interface {
		GetSyncMetadata() (*domain.SyncMetadata, error)
	}

	service struct {
		log  *log.Logger
		repo Repository
	}
)

func NewService(log *log.Logger, repo Repository) Service {
	return &service{
		log:  log,
		repo: repo,
	}
}

func (s *service) GetSyncMetadata() (*domain.SyncMetadata, error) {
	return s.repo.GetSyncMetadata()
}
