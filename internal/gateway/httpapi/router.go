package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	usersv1 "desafio-api/gen/proto/users/v1"
	moviesv1 "desafio-api/gen/proto/movies/v1"
	"desafio-api/internal/gateway/auth"
	"desafio-api/internal/gateway/docs"
)

type RouterDeps struct {
	Users   usersv1.UsersServiceClient
	Movies  MoviesClients
	JWT     *auth.TokenIssuer
	Timeout time.Duration
}

type MoviesClients struct {
	Command moviesv1.MoviesCommandServiceClient
	Query   moviesv1.MoviesQueryServiceClient
}

func NewRouter(d RouterDeps) http.Handler {
	if d.Timeout == 0 {
		d.Timeout = 15 * time.Second
	}

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(d.Timeout))

	r.Get("/openapi.yaml", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/yaml")
		_, _ = w.Write(docs.OpenAPI)
	})
	r.Get("/docs", docs.SwaggerUI("/openapi.yaml"))

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	r.Route("/v1", func(r chi.Router) {
		r.Post("/users", registerHandler(d))
		r.Post("/auth/login", loginHandler(d))

		r.Group(func(r chi.Router) {
			r.Use(authMiddleware(d.JWT))
			r.Get("/movies", listMoviesHandler(d))
			r.Get("/movies/{id}", getMovieHandler(d))
			r.Post("/movies", createMovieHandler(d))
			r.Put("/movies/{id}", updateMovieHandler(d))
			r.Delete("/movies/{id}", deleteMovieHandler(d))
		})
	})

	return r
}

func registerHandler(d RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		var body struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Email == "" || body.Password == "" {
			writeErr(w, http.StatusBadRequest, "invalid_body")
			return
		}
		res, err := d.Users.Register(ctx, &usersv1.RegisterRequest{Email: body.Email, Password: body.Password})
		if err != nil {
			writeGRPC(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"user_id": res.GetUserId(), "email": res.GetEmail()})
	}
}

func loginHandler(d RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		var body struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Email == "" || body.Password == "" {
			writeErr(w, http.StatusBadRequest, "invalid_body")
			return
		}
		res, err := d.Users.Login(ctx, &usersv1.LoginRequest{Email: body.Email, Password: body.Password})
		if err != nil {
			writeGRPC(w, err)
			return
		}
		token, err := d.JWT.Issue(res.GetUserId(), res.GetEmail())
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "token_error")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"access_token": token, "token_type": "Bearer", "expires_in": int((24 * time.Hour).Seconds())})
	}
}

func authMiddleware(issuer *auth.TokenIssuer) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := r.Header.Get("Authorization")
			const p = "Bearer "
			if len(h) < len(p) || !strings.EqualFold(h[:len(p)], p) {
				writeErr(w, http.StatusUnauthorized, "missing_token")
				return
			}
			raw := strings.TrimSpace(h[len(p):])
			if _, err := issuer.Parse(raw); err != nil {
				writeErr(w, http.StatusUnauthorized, "invalid_token")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func listMoviesHandler(d RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ps, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
		token := r.URL.Query().Get("page_token")
		ctx := r.Context()
		res, err := d.Movies.Query.ListMovies(ctx, &moviesv1.ListMoviesRequest{
			PageSize:  int32(ps),
			PageToken: token,
		})
		if err != nil {
			writeGRPC(w, err)
			return
		}
		movies := make([]map[string]any, 0, len(res.GetMovies()))
		for _, m := range res.GetMovies() {
			movies = append(movies, map[string]any{"id": m.GetId(), "title": m.GetTitle(), "year": m.GetYear()})
		}
		writeJSON(w, http.StatusOK, map[string]any{"movies": movies, "next_page_token": res.GetNextPageToken()})
	}
}

func getMovieHandler(d RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid_id")
			return
		}
		res, err := d.Movies.Query.GetMovie(r.Context(), &moviesv1.GetMovieRequest{Id: id})
		if err != nil {
			writeGRPC(w, err)
			return
		}
		m := res.GetMovie()
		writeJSON(w, http.StatusOK, map[string]any{"id": m.GetId(), "title": m.GetTitle(), "year": m.GetYear()})
	}
}

func createMovieHandler(d RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Title string `json:"title"`
			Year  string `json:"year"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Title == "" || body.Year == "" {
			writeErr(w, http.StatusBadRequest, "invalid_body")
			return
		}
		res, err := d.Movies.Command.CreateMovie(r.Context(), &moviesv1.CreateMovieRequest{Title: body.Title, Year: body.Year})
		if err != nil {
			writeGRPC(w, err)
			return
		}
		m := res.GetMovie()
		writeJSON(w, http.StatusCreated, map[string]any{"id": m.GetId(), "title": m.GetTitle(), "year": m.GetYear()})
	}
}

func updateMovieHandler(d RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid_id")
			return
		}
		var body struct {
			Title string `json:"title"`
			Year  string `json:"year"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Title == "" || body.Year == "" {
			writeErr(w, http.StatusBadRequest, "invalid_body")
			return
		}
		res, err := d.Movies.Command.UpdateMovie(r.Context(), &moviesv1.UpdateMovieRequest{Id: id, Title: body.Title, Year: body.Year})
		if err != nil {
			writeGRPC(w, err)
			return
		}
		m := res.GetMovie()
		writeJSON(w, http.StatusOK, map[string]any{"id": m.GetId(), "title": m.GetTitle(), "year": m.GetYear()})
	}
}

func deleteMovieHandler(d RouterDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid_id")
			return
		}
		if _, err := d.Movies.Command.DeleteMovie(r.Context(), &moviesv1.DeleteMovieRequest{Id: id}); err != nil {
			writeGRPC(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func writeErr(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]any{"error": map[string]string{"code": code}})
}

func writeGRPC(w http.ResponseWriter, err error) {
	st, ok := status.FromError(err)
	if !ok {
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}
	switch st.Code() {
	case codes.InvalidArgument:
		writeErr(w, http.StatusBadRequest, st.Message())
	case codes.NotFound:
		writeErr(w, http.StatusNotFound, st.Message())
	case codes.AlreadyExists:
		writeErr(w, http.StatusConflict, st.Message())
	case codes.Unauthenticated:
		writeErr(w, http.StatusUnauthorized, st.Message())
	default:
		writeErr(w, http.StatusInternalServerError, st.Message())
	}
}
