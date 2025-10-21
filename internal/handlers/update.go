package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/sirupsen/logrus"
)

// @Summary Обновить подписку
// @Description Полностью обновляет запись подписки по ID
// @Tags subscriptions
// @Accept json
// @Param id path int true "ID подписки"
// @Param subscription body createReq true "Данные для обновления"
// @Success 204 {string} string "no content"
// @Failure 400 {string} string "invalid id/body"
// @Failure 500 {string} string "db error"
// @Router /subscriptions/{id} [put]
func updateSubscription(db *sqlx.DB, logger *logrus.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := chi.URLParam(r, "id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		var req createReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid body", http.StatusBadRequest)
			return
		}
		// for simplicity, allow partial updates (only provided fields will update)
		// Here we implement full update for the fields (simple approach)
		if _, err := uuid.Parse(req.UserID); err != nil {
			http.Error(w, "user_id must be UUID", http.StatusBadRequest)
			return
		}
		sm, sy, err := parseMonthYear(req.StartDate)
		if err != nil {
			http.Error(w, "invalid start_date: "+err.Error(), http.StatusBadRequest)
			return
		}
		var em, ey *int
		if req.EndDate != "" {
			m, y, err := parseMonthYear(req.EndDate)
			if err != nil {
				http.Error(w, "invalid end_date: "+err.Error(), http.StatusBadRequest)
				return
			}
			em = &m
			ey = &y
		}
		q := `UPDATE subscriptions SET service_name=$1, price=$2, user_id=$3, start_month=$4, start_year=$5, end_month=$6, end_year=$7 WHERE id=$8`
		if _, err := db.Exec(q, req.ServiceName, req.Price, req.UserID, sm, sy, em, ey, id); err != nil {
			logger.Errorf("update err: %v", err)
			http.Error(w, "db error", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
