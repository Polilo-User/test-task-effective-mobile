//go:generate mockgen -destination=./mocks/http_mock.go -package mocks github.com/Polilo-User/test-task-effective-mobile/internal/transport/http Users,DB

package http

import (
	"context"
	"net/http"

	_ "github.com/Polilo-User/test-task-effective-mobile/docs"
	subModel "github.com/Polilo-User/test-task-effective-mobile/internal/service/subs/model"
	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5/pgxpool"
	httpSwagger "github.com/swaggo/http-swagger"
)

type Subs interface {
	CreateSubscription(ctx context.Context, sub *subModel.Sub) (*subModel.Sub, error)
	GetSubscription(ctx context.Context, ID string) (*subModel.Sub, error)
	DeleteSubscription(ctx context.Context, ID string) error
	UpdateSubscription(ctx context.Context, ID string, sub *subModel.Sub) (newSub *subModel.Sub, err error)
	GetTotalCostByPeriod(ctx context.Context, req subModel.GetTotalCostRequest) (int64, error)
}

type DB interface {
	Pool() *pgxpool.Pool
}

type Server struct {
	subs Subs
	db   DB
}

func New(s Subs, db DB) *Server {
	return &Server{
		subs: s,
		db:   db,
	}
}

func (s *Server) AddRoutes(r *mux.Router) error {
	r.HandleFunc("/health", s.healthCheck).Methods(http.MethodGet)
	r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	r = r.PathPrefix("/v1").Subrouter()

	r.HandleFunc("/subs", s.createSub).Methods(http.MethodPost)                       // Done
	r.HandleFunc("/subs/{id}", s.getSub).Methods(http.MethodGet)                      // Done
	r.HandleFunc("/subs/{id}", s.deleteSub).Methods(http.MethodDelete)                // Done
	r.HandleFunc("/subs/{id}", s.updateSub).Methods(http.MethodPatch)                 // Done
	r.HandleFunc("/subs/metrics/total-cost", s.getTotalCost).Methods(http.MethodPost) // Done

	return nil
}

func (s *Server) healthCheck(w http.ResponseWriter, r *http.Request) {
	err := s.db.Pool().Ping(r.Context())
	if err != nil {
		handleError(r.Context(), w, err)
		return
	}

	w.WriteHeader(http.StatusOK)
}
