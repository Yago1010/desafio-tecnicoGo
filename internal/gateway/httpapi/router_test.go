package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	moviesv1 "desafio-api/gen/proto/movies/v1"
	usersv1 "desafio-api/gen/proto/users/v1"
	"desafio-api/internal/gateway/auth"

	"google.golang.org/grpc"
)

type fakeUsers struct{}

func (fakeUsers) Register(_ context.Context, in *usersv1.RegisterRequest, _ ...grpc.CallOption) (*usersv1.RegisterResponse, error) {
	if in.GetEmail() == "dup@x.com" {
		return nil, status.Error(codes.AlreadyExists, "email in use")
	}
	return &usersv1.RegisterResponse{UserId: "u-1", Email: in.GetEmail()}, nil
}

func (fakeUsers) Login(_ context.Context, in *usersv1.LoginRequest, _ ...grpc.CallOption) (*usersv1.LoginResponse, error) {
	if in.GetPassword() == "bad" {
		return nil, status.Error(codes.Unauthenticated, "nope")
	}
	return &usersv1.LoginResponse{UserId: "u-1", Email: in.GetEmail()}, nil
}

type fakeMoviesCmd struct{}

func (fakeMoviesCmd) CreateMovie(_ context.Context, in *moviesv1.CreateMovieRequest, _ ...grpc.CallOption) (*moviesv1.CreateMovieResponse, error) {
	return &moviesv1.CreateMovieResponse{Movie: &moviesv1.Movie{Id: 99, Title: in.GetTitle(), Year: in.GetYear()}}, nil
}

func (fakeMoviesCmd) UpdateMovie(_ context.Context, in *moviesv1.UpdateMovieRequest, _ ...grpc.CallOption) (*moviesv1.UpdateMovieResponse, error) {
	return &moviesv1.UpdateMovieResponse{Movie: &moviesv1.Movie{Id: in.GetId(), Title: in.GetTitle(), Year: in.GetYear()}}, nil
}

func (fakeMoviesCmd) DeleteMovie(_ context.Context, _ *moviesv1.DeleteMovieRequest, _ ...grpc.CallOption) (*moviesv1.DeleteMovieResponse, error) {
	return &moviesv1.DeleteMovieResponse{}, nil
}

type fakeMoviesQry struct{}

func (fakeMoviesQry) ListMovies(_ context.Context, _ *moviesv1.ListMoviesRequest, _ ...grpc.CallOption) (*moviesv1.ListMoviesResponse, error) {
	return &moviesv1.ListMoviesResponse{
		Movies: []*moviesv1.Movie{{Id: 1, Title: "A", Year: "1900"}},
	}, nil
}

func (fakeMoviesQry) GetMovie(_ context.Context, in *moviesv1.GetMovieRequest, _ ...grpc.CallOption) (*moviesv1.GetMovieResponse, error) {
	if in.GetId() == 404 {
		return nil, status.Error(codes.NotFound, "missing")
	}
	return &moviesv1.GetMovieResponse{Movie: &moviesv1.Movie{Id: in.GetId(), Title: "T", Year: "2000"}}, nil
}

func testRouter() http.Handler {
	return NewRouter(RouterDeps{
		Users: fakeUsers{},
		Movies: MoviesClients{
			Command: fakeMoviesCmd{},
			Query:   fakeMoviesQry{},
		},
		JWT:     auth.NewTokenIssuer("unit-test-secret", time.Hour),
		Timeout: 5 * time.Second,
	})
}

func TestHealthzAndOpenAPI(t *testing.T) {
	srv := httptest.NewServer(testRouter())
	defer srv.Close()

	for _, path := range []string{"/healthz", "/openapi.yaml"} {
		res, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if res.StatusCode != http.StatusOK {
			t.Fatalf("%s: %d", path, res.StatusCode)
		}
	}
}

func TestRegisterAndLoginFlow(t *testing.T) {
	srv := httptest.NewServer(testRouter())
	defer srv.Close()

	reg, err := http.Post(srv.URL+"/v1/users", "application/json", strings.NewReader(`{"email":"a@b.com","password":"SenhaSegura1"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer reg.Body.Close()
	if reg.StatusCode != http.StatusCreated {
		t.Fatalf("register status %d", reg.StatusCode)
	}

	login, err := http.Post(srv.URL+"/v1/auth/login", "application/json", strings.NewReader(`{"email":"a@b.com","password":"SenhaSegura1"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer login.Body.Close()
	if login.StatusCode != http.StatusOK {
		t.Fatalf("login status %d", login.StatusCode)
	}
	var body struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(login.Body).Decode(&body); err != nil || body.AccessToken == "" {
		t.Fatalf("token decode: %v %+v", err, body)
	}

	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/v1/movies?page_size=2", nil)
	req.Header.Set("Authorization", "Bearer "+body.AccessToken)
	list, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer list.Body.Close()
	if list.StatusCode != http.StatusOK {
		t.Fatalf("list %d", list.StatusCode)
	}
}

func TestMoviesRequireAuth(t *testing.T) {
	srv := httptest.NewServer(testRouter())
	defer srv.Close()

	res, err := http.Get(srv.URL + "/v1/movies")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 got %d", res.StatusCode)
	}
}

func TestCreateMovieWithAuth(t *testing.T) {
	srv := httptest.NewServer(testRouter())
	defer srv.Close()

	login, err := http.Post(srv.URL+"/v1/auth/login", "application/json", strings.NewReader(`{"email":"x@y.com","password":"ok"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer login.Body.Close()
	b, _ := io.ReadAll(login.Body)
	var tok struct {
		AccessToken string `json:"access_token"`
	}
	_ = json.Unmarshal(b, &tok)

	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/v1/movies", strings.NewReader(`{"title":"N","year":"2020"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+tok.AccessToken)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create %d", res.StatusCode)
	}
}
