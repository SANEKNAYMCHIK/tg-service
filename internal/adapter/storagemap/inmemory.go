package storagemap

import (
	"context"
	"fmt"
	"sync"

	"github.com/SANEKNAYMCHIK/tg-service/internal/domain"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/auth/qrlogin"
)

type Storage struct {
	mu       sync.Mutex // or RWMutex
	sessions map[int]*domain.Session
	lastID   int
}

func NewStorage() *Storage {
	return &Storage{
		sessions: make(map[int]*domain.Session),
		lastID:   0,
	}
}

func (st *Storage) Add(se *domain.Session) {
	st.mu.Lock()
	defer st.mu.Unlock()
	st.sessions[se.ID] = se
}

func (st *Storage) Delete(id int) {
	st.mu.Lock()
	defer st.mu.Unlock()
	delete(st.sessions, id)
}

func (st *Storage) Get(id int) (*domain.Session, bool) {
	st.mu.Lock()
	defer st.mu.Unlock()
	val, ok := st.sessions[id]
	return val, ok
}

func (st *Storage) generateID() int {
	st.lastID++
	return st.lastID
}

func (st *Storage) CreateSession() (*domain.Session, string, error) {
	id := st.generateID()
	ctx, cancel := context.WithCancel(context.Background())
	client := telegram.NewClient(telegram.TestAppID, telegram.TestAppHash, telegram.Options{})
	session := &domain.Session{
		ID:     id,
		Client: client,
		Ctx:    ctx,
		Cancel: cancel,
	}
	st.Add(session)
	var qrCode string
	qrChan := make(chan string, 1)
	go func() {
		if err := client.Run(context.Background(), func(ctx context.Context) error {
			api := client.API()
			session.Api = api
			qr := qrlogin.NewQR(api, telegram.TestAppID, telegram.TestAppHash, qrlogin.Options{})
			tgAuth, err := qr.Auth(ctx, nil, func(ctx context.Context, token qrlogin.Token) error {
				qrChan <- token.URL()
				fmt.Printf("QR URL: %s\n", token.URL())
				return nil
			})
			if err != nil {
				return fmt.Errorf("some error with Authorization: %w", err)
			}
			fmt.Printf("Authorized: %s\n\n", tgAuth.User)
			// some actions
			<-ctx.Done()
			api.AuthLogOut(ctx)
			return nil
		}); err != nil {
			fmt.Printf("session error: %w\n", err)
		}
	}()
	qrCode = <-qrChan
	return session, qrCode, nil
}

func (st *Storage) DeleteSession(id int) {
	val, ok := st.Get(id)
	if !ok {
		return
	}
	val.Cancel()
	st.Delete(id)
}
