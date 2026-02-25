package task

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

func NextDate(now time.Time, dstart, repeat string) (string, error) {
	if repeat == "" {
		return "", errors.New("repeat is empty")
	}

	start, err := time.Parse("20060102", dstart)
	if err != nil {
		return "", err
	}

	parts := strings.Split(repeat, " ")
	rule := parts[0]

	switch rule {
	case "y":
		date := start

		for {
			date = date.AddDate(1, 0, 0)
			if date.After(now) {
				return date.Format("20060102"), nil
			}
		}

	case "d":
		if len(parts) < 2 {
			return "", fmt.Errorf("invalid length format: expected 2 [d number], got %d", len(parts))
		}

		days, err := strconv.Atoi(parts[1])
		if err != nil || days <= 0 || days > 400 {
			return "", errors.New("invalid days interval (expected from 1 - 400)")
		}

		date := start
		for {
			date = date.AddDate(0, 0, days)
			if date.After(now) {
				return date.Format("20060102"), nil
			}
		}

	case "w":
		if len(parts) < 2 {
			return "", errors.New("invalid w format")
		}

		days := strings.Split(parts[1], ",")
		for _, d := range days {
			val, err := strconv.Atoi(strings.TrimSpace(d))
			if err != nil || val < 1 || val > 7 {
				return "", errors.New("invalid weekday")
			}
		}

		res := start
		for {
			res = res.AddDate(0, 0, 1)
			w := int(res.Weekday())
			if w == 0 {
				w = 7
			}

			if isDigitInList(strconv.Itoa(w), parts[1]) && res.After(now) {
				return res.Format("20060102"), nil
			}
			if res.After(now.AddDate(2, 0, 0)) {
				break
			}
		}
		return "", errors.New("not found")

	case "m":
		if len(parts) < 2 {
			return "", errors.New("invalid m format")
		}

		daysStr := parts[1]
		monthsStr := ""
		if len(parts) > 2 {
			monthsStr = parts[2]
		}

		dayParts := strings.Split(daysStr, ",")
		for _, dp := range dayParts {
			d, err := strconv.Atoi(strings.TrimSpace(dp))

			if err != nil || d == 0 || d < -2 || d > 31 {
				return "", errors.New("invalid month day")
			}
		}

		res := start
		for {
			res = res.AddDate(0, 0, 1)

			if monthsStr != "" {
				if !isDigitInList(strconv.Itoa(int(res.Month())), monthsStr) {
					continue
				}
			}

			if checkMonthDay(res, daysStr) && res.After(now) {
				return res.Format("20060102"), nil
			}

			if res.After(now.AddDate(5, 0, 0)) {
				break
			}
		}
		return "", errors.New("not found")

	default:
		return "", errors.New("there is no suitable format")
	}
}

func isDigitInList(digit, list string) bool {
	parts := strings.Split(list, ",")
	for _, p := range parts {
		if strings.TrimLeft(strings.TrimSpace(p), "0") == strings.TrimLeft(digit, "0") {
			return true
		}
	}
	return false
}

func checkMonthDay(t time.Time, daysStr string) bool {
	days := strings.Split(daysStr, ",")
	lastDay := time.Date(t.Year(), t.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()

	for _, d := range days {
		d = strings.TrimSpace(d)
		dayInt, _ := strconv.Atoi(d)

		if dayInt > 0 && t.Day() == dayInt {
			return true
		}

		if dayInt < 0 && t.Day() == lastDay+dayInt+1 {
			return true
		}
	}

	return false
}
