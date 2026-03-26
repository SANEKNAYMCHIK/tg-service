package grpc

import (
	"context"
	"fmt"

	"github.com/SANEKNAYMCHIK/tg-service/internal/proto"
	"github.com/SANEKNAYMCHIK/tg-service/internal/usecase"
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

	// SendMessage logic
	_ = session

	return &proto.SendMessageResponse{
		MessageId: 0,
	}, nil
}

func (s *Server) SubscribeMessages(
	req *proto.SubscribeMessagesRequest,
	stream proto.TelegramService_SubscribeMessagesServer,
) error {
	return nil
}
