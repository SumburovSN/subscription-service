package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/SumburovSN/subscription-service/internal/models"
	"github.com/jmoiron/sqlx"
)

// @Summary Получить список подписок
// @Description Возвращает список всех подписок с фильтрацией по user_id и service_name
// @Tags subscriptions
// @Produce json
// @Param user_id query string false "ID пользователя (UUID)"
// @Param service_name query string false "Название сервиса"
// @Success 200 {array} models.Subscription
// @Failure 500 {string} string "db error"
// @Router /subscriptions [get]
func listSubscriptions(db *sqlx.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// basic list with optional filter ?user_id=...&service_name=...
		userID := r.URL.Query().Get("user_id")
		service := r.URL.Query().Get("service_name")

		q := `SELECT * FROM subscriptions WHERE 1=1`
		args := []interface{}{}
		if userID != "" {
			q += ` AND user_id = $1`
			args = append(args, userID)
		}
		if service != "" {
			if len(args) == 0 {
				q += ` AND service_name = $1`
			} else {
				q += fmt.Sprintf(" AND service_name = $%d", len(args)+1)
			}
			args = append(args, service)
		}
		var subs []models.Subscription
		if err := db.Select(&subs, q, args...); err != nil {
			http.Error(w, "db error: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(subs)
	}
}
