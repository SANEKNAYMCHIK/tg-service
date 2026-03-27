package storagemap

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"sync"

	"github.com/SANEKNAYMCHIK/tg-service/internal/domain"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/auth/qrlogin"
	"github.com/gotd/td/tg"
)

type Storage struct {
	mu       sync.Mutex
	sessions map[string]*domain.Session
	lastID   int
}

func NewStorage() *Storage {
	return &Storage{
		sessions: make(map[string]*domain.Session),
		lastID:   0,
	}
}

func (st *Storage) Add(se *domain.Session) {
	st.mu.Lock()
	defer st.mu.Unlock()
	st.sessions[se.ID] = se
}

func (st *Storage) Delete(id string) {
	st.mu.Lock()
	defer st.mu.Unlock()
	delete(st.sessions, id)
}

func (st *Storage) Get(id string) (*domain.Session, bool) {
	st.mu.Lock()
	defer st.mu.Unlock()
	val, ok := st.sessions[id]
	return val, ok
}

func (st *Storage) generateID() string {
	st.lastID++
	return strconv.Itoa(st.lastID)
}

type updateHandler struct {
	session *domain.Session
}

func (h *updateHandler) Handle(ctx context.Context, u tg.UpdatesClass) error {
	return handleUpdate(h.session, u)
}

func handleSingleUpdate(session *domain.Session, update tg.UpdateClass) {
	if msg, ok := update.(*tg.UpdateNewMessage); ok {
		if m, ok := msg.Message.(*tg.Message); ok {
			session.Updates <- &domain.Message{
				ID:        int64(m.ID),
				Sender:    m.PeerID.String(),
				Text:      m.Message,
				Timestamp: int64(m.Date),
			}
		}
	}
}

func handleUpdate(session *domain.Session, u tg.UpdatesClass) error {
	switch upd := u.(type) {

	case *tg.Updates:
		for _, update := range upd.Updates {
			handleSingleUpdate(session, update)
		}

	case *tg.UpdateShort:
		handleSingleUpdate(session, upd.Update)
	}

	return nil
}

func (st *Storage) CreateSession() (*domain.Session, string, error) {
	appID, err := strconv.Atoi(os.Getenv("APP_ID"))
	if err != nil {
		appID = telegram.TestAppID
		log.Printf("some error: %w\n", err)
	}

	appHash := os.Getenv("APP_HASH")
	if appHash == "" {
		appHash = telegram.TestAppHash
	}
	id := st.generateID()
	ctx, cancel := context.WithCancel(context.Background())
	session := &domain.Session{
		ID:      id,
		Ctx:     ctx,
		Cancel:  cancel,
		Updates: make(chan *domain.Message, 300),
	}
	client := telegram.NewClient(appID, appHash, telegram.Options{
		UpdateHandler: &updateHandler{
			session: session,
		},
	})
	session.Client = client
	st.Add(session)
	var qrCode string
	qrChan := make(chan string, 1)
	go func() {
		if err := client.Run(session.Ctx, func(ctx context.Context) error {
			api := client.API()
			session.Api = api
			qr := qrlogin.NewQR(api, appID, appHash, qrlogin.Options{})
			tgAuth, err := qr.Auth(ctx, nil, func(ctx context.Context, token qrlogin.Token) error {
				qrChan <- token.URL()
				fmt.Printf("session: %s; QR URL: %s\n", session.ID, token.URL())
				return nil
			})
			if err != nil {
				return fmt.Errorf("some error with Authorization: %w", err)
			}
			fmt.Printf("Authorized: %s\n\n", tgAuth.User)
			_, err = api.UpdatesGetState(ctx)
			if err != nil {
				return err
			}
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

func (st *Storage) DeleteSession(id string) {
	val, ok := st.Get(id)
	if !ok {
		return
	}
	val.Cancel()
	close(val.Updates)
	st.Delete(id)
}
