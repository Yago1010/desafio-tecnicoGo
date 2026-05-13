package moviegrpc

import (
	"context"
	"errors"

	moviesv1 "desafio-api/gen/proto/movies/v1"
	"desafio-api/internal/movies/application/command"
	"desafio-api/internal/movies/application/query"
	"desafio-api/internal/movies/domain"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type CommandServer struct {
	moviesv1.UnimplementedMoviesCommandServiceServer
	svc *command.Service
}

func NewCommandServer(svc *command.Service) *CommandServer {
	return &CommandServer{svc: svc}
}

func (s *CommandServer) CreateMovie(ctx context.Context, req *moviesv1.CreateMovieRequest) (*moviesv1.CreateMovieResponse, error) {
	m, err := s.svc.Create(ctx, req.GetTitle(), req.GetYear())
	if err != nil {
		return nil, mapErr(err)
	}
	return &moviesv1.CreateMovieResponse{Movie: toPB(m)}, nil
}

func (s *CommandServer) UpdateMovie(ctx context.Context, req *moviesv1.UpdateMovieRequest) (*moviesv1.UpdateMovieResponse, error) {
	m, err := s.svc.Update(ctx, req.GetId(), req.GetTitle(), req.GetYear())
	if err != nil {
		return nil, mapErr(err)
	}
	return &moviesv1.UpdateMovieResponse{Movie: toPB(m)}, nil
}

func (s *CommandServer) DeleteMovie(ctx context.Context, req *moviesv1.DeleteMovieRequest) (*moviesv1.DeleteMovieResponse, error) {
	if err := s.svc.Delete(ctx, req.GetId()); err != nil {
		return nil, mapErr(err)
	}
	return &moviesv1.DeleteMovieResponse{}, nil
}

type QueryServer struct {
	moviesv1.UnimplementedMoviesQueryServiceServer
	svc *query.Service
}

func NewQueryServer(svc *query.Service) *QueryServer {
	return &QueryServer{svc: svc}
}

func (s *QueryServer) ListMovies(ctx context.Context, req *moviesv1.ListMoviesRequest) (*moviesv1.ListMoviesResponse, error) {
	size := req.GetPageSize()
	items, next, err := s.svc.List(ctx, size, req.GetPageToken())
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]*moviesv1.Movie, 0, len(items))
	for i := range items {
		out = append(out, toPB(&items[i]))
	}
	return &moviesv1.ListMoviesResponse{Movies: out, NextPageToken: next}, nil
}

func (s *QueryServer) GetMovie(ctx context.Context, req *moviesv1.GetMovieRequest) (*moviesv1.GetMovieResponse, error) {
	m, err := s.svc.Get(ctx, req.GetId())
	if err != nil {
		return nil, mapErr(err)
	}
	return &moviesv1.GetMovieResponse{Movie: toPB(m)}, nil
}

func toPB(m *domain.Movie) *moviesv1.Movie {
	if m == nil {
		return nil
	}
	return &moviesv1.Movie{
		Id:    m.ID,
		Title: m.Title,
		Year:  m.Year,
	}
}

func mapErr(err error) error {
	switch {
	case errors.Is(err, domain.ErrMovieNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, domain.ErrValidation):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}
