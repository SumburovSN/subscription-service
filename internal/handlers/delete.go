package handlers

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
	"github.com/sirupsen/logrus"
)

// @Summary Удалить подписку
// @Description Удаляет запись подписки по ID
// @Tags subscriptions
// @Param id path int true "ID подписки"
// @Success 204 {string} string "no content"
// @Failure 400 {string} string "invalid id"
// @Failure 500 {string} string "db error"
// @Router /subscriptions/{id} [delete]
func deleteSubscription(db *sqlx.DB, logger *logrus.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := chi.URLParam(r, "id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		if _, err := db.Exec("DELETE FROM subscriptions WHERE id=$1", id); err != nil {
			logger.Errorf("delete err: %v", err)
			http.Error(w, "db error", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
