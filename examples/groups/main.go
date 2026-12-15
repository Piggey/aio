package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"strconv"
	"sync"

	"github.com/Piggey/aio"
)

type (
	User struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	}

	UserIDRequest struct {
		ID int `path:"id" validate:"gt=0" json:"-" xml:"-"`
	}

	CreateUserRequest struct {
		Name string `json:"name" validate:"required,max=50"`
	}

	CreateUserResponse struct {
		ID       int    `json:"id"`
		Name     string `json:"name"`
		Location string `header:"Location" json:"-" xml:"-"`
	}

	HealthResponse struct {
		Status string `json:"status"`
	}
)

type userStore struct {
	mu     sync.Mutex
	nextID int
	users  map[int]User
}

func main() {
	slog.SetLogLoggerLevel(slog.LevelDebug)

	store := userStore{nextID: 1, users: map[int]User{}}

	app := aio.New("groups example", "v1.0.0", aio.WithPrefix("/api"))

	// GET /api/health
	app.Get("/health", func(ctx context.Context, _ aio.Empty) (HealthResponse, error) {
		return HealthResponse{Status: "ok"}, nil
	})

	// Wszystkie endpointy ponizej maja prefiks /api/users i tag "/api/users" w OpenAPI.
	users := app.Group("/users")
	users.UseEndpointOptions(aio.WithErrorStatusCodes(http.StatusBadRequest, http.StatusNotFound))

	// POST /api/users -> 201 z naglowkiem Location
	users.Post("/", func(ctx context.Context, req CreateUserRequest) (CreateUserResponse, error) {
		store.mu.Lock()
		defer store.mu.Unlock()

		user := User{ID: store.nextID, Name: req.Name}
		store.users[user.ID] = user
		store.nextID++

		return CreateUserResponse{
			ID:       user.ID,
			Name:     user.Name,
			Location: "/api/users/" + strconv.Itoa(user.ID),
		}, nil
	}, aio.WithSummary("Tworzy uzytkownika"))

	// GET /api/users/{id}
	users.Get("/{id}", func(ctx context.Context, req UserIDRequest) (User, error) {
		store.mu.Lock()
		defer store.mu.Unlock()

		user, ok := store.users[req.ID]
		if !ok {
			return User{}, aio.ErrNotFound
		}

		return user, nil
	}, aio.WithSummary("Zwraca uzytkownika"))

	// Zagniezdzona grupa dziedziczy middleware'y i opcje rodzica w chwili utworzenia.
	admin := users.Group("/admin")
	admin.UseMiddleware(func(next aio.HandlerFunc) aio.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) error {
			if r.Header.Get("X-Admin") != "true" {
				return aio.ErrForbidden
			}

			return next(w, r)
		}
	})
	admin.UseEndpointOptions(aio.WithErrorStatusCodes(http.StatusForbidden))

	// DELETE /api/users/admin/{id} -> 204, bo Out jest pusty
	admin.Delete("/{id}", func(ctx context.Context, req UserIDRequest) (aio.Empty, error) {
		store.mu.Lock()
		defer store.mu.Unlock()

		if _, ok := store.users[req.ID]; !ok {
			return aio.Empty{}, aio.ErrNotFound
		}

		delete(store.users, req.ID)
		return aio.Empty{}, nil
	}, aio.WithSummary("Usuwa uzytkownika (tylko admin)"))

	err := app.Run(":8080")
	if err != nil {
		log.Fatalf("app.Run: %v", err)
	}
}
