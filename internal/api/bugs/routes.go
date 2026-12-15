package bugs

import (
	"net/http"

	"github.com/blacktag/bugby-Go/internal/database"
)

type Middleware func(http.Handler) http.Handler

type RouteOptions struct {
	CreateBug  []Middleware
	ListBugs   []Middleware
	GetBugByID []Middleware
	PatchBug   []Middleware
	DeleteBug  []Middleware
}

func RegisterRoutes(mux *http.ServeMux, db *database.Queries, opts RouteOptions) {
	repo := NewRepository(db)
	service := NewBugService(repo)
	handler := NewBugHandler(service)

	mux.Handle("POST /api/v2/bugs", chain(opts.CreateBug, http.HandlerFunc(handler.CreateBug)))
	mux.Handle("GET /api/v2/bugs", chain(opts.ListBugs, http.HandlerFunc(handler.ListBugs)))
	mux.Handle("GET /api/v2/bugs/{id}", chain(opts.GetBugByID, http.HandlerFunc(handler.GetBugByID)))
	mux.Handle("PATCH /api/v2/bugs/{id}", chain(opts.PatchBug, http.HandlerFunc(handler.PatchBug)))
	mux.Handle("DELETE /api/v2/bugs/{id}", chain(opts.DeleteBug, http.HandlerFunc(handler.DeleteBug)))
}

func chain(middlewares []Middleware, handler http.Handler) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}
	return handler
}