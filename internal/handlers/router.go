package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
	"github.com/sirupsen/logrus"

	httpSwagger "github.com/swaggo/http-swagger"
)

// NewRouter returns chi router with routes
func NewRouter(db *sqlx.DB, logger *logrus.Logger) *chi.Mux {
	r := chi.NewRouter()

	// middleware simple logger
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			logger.Infof("%s %s", r.Method, r.RequestURI)
			next.ServeHTTP(w, r)
		})
	})

	// CRUD
	r.Post("/subscriptions", createSubscription(db, logger))     // create
	r.Get("/subscriptions/{id}", getSubscription(db))            // read
	r.Put("/subscriptions/{id}", updateSubscription(db, logger)) // update
	r.Delete("/subscriptions/{id}", deleteSubscription(db, logger))
	r.Get("/subscriptions", listSubscriptions(db)) // list

	// sum endpoint
	r.Get("/subscriptions/sum", sumSubscriptions(db))

	// swagger (if generated) could be mounted:
	r.Get("/swagger/*", httpSwagger.WrapHandler)

	return r
}
