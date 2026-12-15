package users

import (
	"net/http"

	"github.com/blacktag/bugby-Go/internal/database"
)

// Middleware is standard http middleware, composable per route in RegisterRoutes.
type Middleware func(http.Handler) http.Handler

// RouteOptions attaches middleware chains to specific user routes without coupling to concrete implementations.
type RouteOptions struct {
	CreateUser  []Middleware
	ListUsers   []Middleware
	GetUserByID []Middleware
	PatchUser   []Middleware
	DeleteUser  []Middleware
}

func RegisterRoutes(mux *http.ServeMux, db *database.Queries, opts RouteOptions) {
	userRepo := NewRepository(db)
	userService := NewUserService(userRepo)
	userHandler := NewUserHandler(userService)

	mux.Handle("POST /api/v2/users", chain(opts.CreateUser, http.HandlerFunc(userHandler.CreateUser)))
	mux.Handle("GET /api/v2/users", chain(opts.ListUsers, http.HandlerFunc(userHandler.ListUsers)))
	mux.Handle("GET /api/v2/users/{id}", chain(opts.GetUserByID, http.HandlerFunc(userHandler.GetUserByID)))
	mux.Handle("PATCH /api/v2/users/{id}", chain(opts.PatchUser, http.HandlerFunc(userHandler.PatchUser)))
	mux.Handle("DELETE /api/v2/users/{id}", chain(opts.DeleteUser, http.HandlerFunc(userHandler.DeleteUser)))
}

func chain(middlewares []Middleware, handler http.Handler) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}
	return handler
}