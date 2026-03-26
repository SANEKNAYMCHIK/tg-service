package usecase

import (
	"github.com/SANEKNAYMCHIK/tg-service/internal/domain"
)

type SessionsStorage interface {
	Add(se *domain.Session)
	Delete(id string)
	Get(id string) (*domain.Session, bool)
	CreateSession() (*domain.Session, string, error)
	DeleteSession(id string)
}

type StorageUseCase struct {
	sessionsStorage SessionsStorage
}

func NewStorageUseCase(ss SessionsStorage) *StorageUseCase {
	return &StorageUseCase{
		sessionsStorage: ss,
	}
}

func (stUC *StorageUseCase) Add(se *domain.Session) {
	stUC.sessionsStorage.Add(se)
}

func (stUC *StorageUseCase) Delete(id string) {
	stUC.sessionsStorage.Delete(id)
}

func (stUC *StorageUseCase) Get(id string) (*domain.Session, bool) {
	return stUC.sessionsStorage.Get(id)
}

func (stUC *StorageUseCase) CreateSession() (*domain.Session, string, error) {
	return stUC.sessionsStorage.CreateSession()
}

func (stUC *StorageUseCase) DeleteSession(id string) {
	stUC.sessionsStorage.DeleteSession(id)
}
