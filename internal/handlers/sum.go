package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/jmoiron/sqlx"
)

// @Summary Получить сумму подписок за период
// @Description Рассчитывает общую сумму стоимости подписок за указанный период
// @Tags subscriptions
// @Produce json
// @Param from query string true "Начало периода (MM-YYYY)"
// @Param to query string true "Конец периода (MM-YYYY)"
// @Param user_id query string false "UUID пользователя"
// @Param service_name query string false "Название сервиса"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {string} string "invalid or missing params"
// @Failure 500 {string} string "db error"
// @Router /subscriptions/sum [get]
func sumSubscriptions(db *sqlx.DB) http.HandlerFunc {
	// ожидание query params: from=MM-YYYY, to=MM-YYYY, optional user_id, service_name
	return func(w http.ResponseWriter, r *http.Request) {
		from := r.URL.Query().Get("from")
		to := r.URL.Query().Get("to")
		if from == "" || to == "" {
			http.Error(w, "from and to are required in MM-YYYY format", http.StatusBadRequest)
			return
		}
		fm, fy, err := parseMonthYear(from)
		if err != nil {
			http.Error(w, "invalid from: "+err.Error(), http.StatusBadRequest)
			return
		}
		tm, ty, err := parseMonthYear(to)
		if err != nil {
			http.Error(w, "invalid to: "+err.Error(), http.StatusBadRequest)
			return
		}
		periodStart := fy*12 + fm
		periodEnd := ty*12 + tm
		if periodEnd < periodStart {
			http.Error(w, "to must be after from", http.StatusBadRequest)
			return
		}

		userID := r.URL.Query().Get("user_id")
		service := r.URL.Query().Get("service_name")

		// build query: select subscriptions that potentially overlap with given period
		// condition: start <= periodEnd AND (end IS NULL OR end >= periodStart)
		// represent keys as (year*100+month) to compare
		base := `SELECT id, service_name, price, user_id, start_month, start_year, end_month, end_year
		         FROM subscriptions
		         WHERE (start_year*100 + start_month) <= $1
		           AND COALESCE(end_year*100 + end_month, 999999) >= $2`
		args := []interface{}{ty*100 + tm, fy*100 + fm}
		if userID != "" {
			base += fmt.Sprintf(" AND user_id = $%d", len(args)+1)
			args = append(args, userID)
		}
		if service != "" {
			base += fmt.Sprintf(" AND service_name = $%d", len(args)+1)
			args = append(args, service)
		}

		type subRow struct {
			ID         int           `db:"id"`
			Service    string        `db:"service_name"`
			Price      int           `db:"price"`
			UserID     string        `db:"user_id"`
			StartMonth int           `db:"start_month"`
			StartYear  int           `db:"start_year"`
			EndMonth   sql.NullInt64 `db:"end_month"`
			EndYear    sql.NullInt64 `db:"end_year"`
		}

		var subs []subRow
		if err := db.Select(&subs, base, args...); err != nil {
			http.Error(w, "db error: "+err.Error(), http.StatusInternalServerError)
			return
		}

		total := 0
		for _, s := range subs {
			subStart := s.StartYear*12 + s.StartMonth
			subEnd := periodEnd
			if s.EndYear.Valid && s.EndMonth.Valid {
				e := int(s.EndYear.Int64)*12 + int(s.EndMonth.Int64)
				if e < subEnd {
					subEnd = e
				}
			}
			// overlap
			ovStart := maxInt(subStart, periodStart)
			ovEnd := minInt(subEnd, periodEnd)
			if ovEnd >= ovStart {
				months := ovEnd - ovStart + 1
				total += months * s.Price
			}
		}

		resp := map[string]interface{}{
			"from":  from,
			"to":    to,
			"total": total,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
