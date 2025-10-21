package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/sirupsen/logrus"
)

// @Summary Создать новую подписку
// @Description Добавляет новую запись о подписке
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param subscription body createReq true "Данные новой подписки"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {string} string "invalid body / missing fields"
// @Failure 500 {string} string "db error"
// @Router /subscriptions [post]
func createSubscription(db *sqlx.DB, logger *logrus.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req createReq

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid body: "+err.Error(), http.StatusBadRequest)
			return
		}
		// validate
		if req.ServiceName == "" || req.Price < 0 || req.UserID == "" || req.StartDate == "" {
			http.Error(w, "missing fields", http.StatusBadRequest)
			return
		}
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
		var id int
		q := `INSERT INTO subscriptions (service_name, price, user_id, start_month, start_year, end_month, end_year)
		      VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id, created_at`

		var created time.Time
		if err := db.QueryRowx(q, req.ServiceName, req.Price, req.UserID, sm, sy, em, ey).Scan(&id, &created); err != nil {
			logger.Errorf("insert error: %v", err)
			http.Error(w, "db error: "+err.Error(), http.StatusInternalServerError)
			return
		}
		resp := map[string]interface{}{"id": id, "created_at": created}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}
}
