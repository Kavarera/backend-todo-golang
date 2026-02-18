package server

import (
	"context"
	"todo-backend/internal/model"
	"todo-backend/internal/repository"
	"todo-backend/proto/pb"

	"github.com/google/uuid"
)

type TodoServer struct {
	pb.UnimplementedTodoServiceServer
	repo *repository.PostgresRepo
}

func NewTodoServer(repo *repository.PostgresRepo) *TodoServer {
	return &TodoServer{repo: repo}
}

func toProto(m *model.Todo) *pb.Todo {
	if m == nil {
		return nil
	}

	return &pb.Todo{
		Id:          m.ID,
		Title:       m.Title,
		Description: m.Description,
		IsDone:      m.IsDone,
		IsArchive:   m.IsArchive,
	}
}

func fromCreate(req *pb.CreateTodoRequest) *model.Todo {
	return &model.Todo{
		ID:          uuid.NewString(),
		Title:       req.Title,
		Description: req.Description,
		IsDone:      false,
		IsArchive:   false,
	}
}

func (s *TodoServer) CreateTodo(ctx context.Context, req *pb.CreateTodoRequest) (*pb.CreateTodoResponse, error) {
	m := fromCreate(req)
	if err := s.repo.CreateTodo(ctx, m); err != nil {
		return nil, err
	}
	return &pb.CreateTodoResponse{Todo: toProto(m)}, nil
}

func (s *TodoServer) GetTodo(ctx context.Context, req *pb.GetTodoRequest) (*pb.GetTodoResponse, error) {
	m, err := s.repo.GetTodo(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return &pb.GetTodoResponse{Todo: toProto(m)}, nil
}
