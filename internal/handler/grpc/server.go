package grpc

import (
	"context"
	"fmt"
	"math/rand"
	"strings"

	"github.com/SANEKNAYMCHIK/tg-service/internal/proto"
	"github.com/SANEKNAYMCHIK/tg-service/internal/usecase"
	"github.com/gotd/td/tg"
)

type Server struct {
	proto.UnimplementedTelegramServiceServer
	storage *usecase.StorageUseCase
}

func NewServer(s *usecase.StorageUseCase) *Server {
	return &Server{
		storage: s,
	}
}

func (s *Server) CreateSession(
	ctx context.Context,
	req *proto.CreateSessionRequest,
) (*proto.CreateSessionResponse, error) {
	session, qr, err := s.storage.CreateSession()
	if err != nil {
		return nil, err
	}
	return &proto.CreateSessionResponse{
		SessionId: session.ID,
		QrCode:    qr,
	}, nil
}

func (s *Server) DeleteSession(
	ctx context.Context,
	req *proto.DeleteSessionRequest,
) (*proto.DeleteSessionResponse, error) {
	s.storage.DeleteSession(req.SessionId)
	return &proto.DeleteSessionResponse{}, nil
}

func (s *Server) SendMessage(
	ctx context.Context,
	req *proto.SendMessageRequest,
) (*proto.SendMessageResponse, error) {
	session, ok := s.storage.Get(req.SessionId)
	if !ok {
		return nil, fmt.Errorf("session not found")
	}

	api := session.Api
	username := strings.TrimPrefix(req.Peer, "@")
	resolved, err := api.ContactsResolveUsername(
		ctx, &tg.ContactsResolveUsernameRequest{
			Username: username,
		},
	)
	if err != nil {
		return nil, err
	}
	if len(resolved.Users) == 0 {
		return nil, fmt.Errorf("user not found")
	}
	user := resolved.Users[0].(*tg.User)

	msg, err := api.MessagesSendMessage(ctx, &tg.MessagesSendMessageRequest{
		Peer: &tg.InputPeerUser{
			UserID:     user.ID,
			AccessHash: user.AccessHash,
		},
		Message:  req.Text,
		RandomID: rand.Int63(),
	})
	if err != nil {
		return nil, err
	}

	return &proto.SendMessageResponse{
		MessageId: int64(msg.(*tg.UpdateShortSentMessage).ID),
	}, nil
}

func (s *Server) SubscribeMessages(
	req *proto.SubscribeMessagesRequest,
	stream proto.TelegramService_SubscribeMessagesServer,
) error {
	session, ok := s.storage.Get(req.SessionId)
	if !ok {
		return fmt.Errorf("session not found")
	}

	for {
		select {
		case msg := <-session.Updates:
			err := stream.Send(&proto.MessageUpdate{
				MessageId: msg.ID,
				From:      msg.Sender,
				Text:      msg.Text,
				Timestamp: msg.Timestamp,
			})
			if err != nil {
				return err
			}

		case <-stream.Context().Done():
			return nil
		}
	}
}
