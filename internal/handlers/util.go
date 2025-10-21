package handlers

import (
	"fmt"
	"strconv"
	"strings"
)

type createReq struct {
	ServiceName string `json:"service_name"`
	Price       int    `json:"price"`
	UserID      string `json:"user_id"`
	StartDate   string `json:"start_date"` // "07-2025"
	EndDate     string `json:"end_date,omitempty"`
}

func parseMonthYear(s string) (month int, year int, err error) {
	parts := strings.Split(s, "-")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid format, expected MM-YYYY")
	}
	// allow both MM-YYYY or M-YYYY
	month, err = strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, err
	}
	year, err = strconv.Atoi(parts[1])
	if err != nil {
		return 0, 0, err
	}
	if month < 1 || month > 12 {
		return 0, 0, fmt.Errorf("month out of range")
	}
	return month, year, nil
}
