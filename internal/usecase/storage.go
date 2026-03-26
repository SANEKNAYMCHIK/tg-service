package usecase

import (
	"github.com/SANEKNAYMCHIK/tg-service/internal/domain"
)

type SessionsStorage interface {
	Add(se *domain.Session)
	Delete(id int)
	Get(id int) (*domain.Session, bool)
	CreateSession() (*domain.Session, string, error)
	DeleteSession(id int)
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

func (stUC *StorageUseCase) Delete(id int) {
	stUC.sessionsStorage.Delete(id)
}

func (stUC *StorageUseCase) Get(id int) (*domain.Session, bool) {
	return stUC.sessionsStorage.Get(id)
}

func (stUC *StorageUseCase) CreateSession() (*domain.Session, string, error) {
	return stUC.sessionsStorage.CreateSession()
}

func (stUC *StorageUseCase) DeleteSession(id int) {
	stUC.sessionsStorage.DeleteSession(id)
}
