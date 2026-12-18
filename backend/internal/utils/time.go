package utils

import "time"

func Now() time.Time {
	loc, _ := time.LoadLocation("Asia/Phnom_Penh")
	return time.Now().In(loc)
}

func Today() string {
	return Now().Format("2006-01-02")
}

func CurrentTime() string {
	return Now().Format("15:04:05")
}

func DateTime() string {
	return Now().Format("2006-01-02 15:04:05")
}

func FormatDate(dateStr string) string {
	if dateStr == "" {
		return ""
	}
	t, err := time.Parse(time.RFC3339, dateStr)
	if err != nil {
		// Fallback for SQL datetime style
		t, err = time.Parse("2006-01-02 15:04:05", dateStr)
		if err != nil {
			return dateStr // fallback to original string
		}
	}
	return t.Format("2006-01-02")
}

func FormatTime(timeStr string) string {
	if timeStr == "" {
		return ""
	}

	t, err := time.Parse(time.RFC3339, timeStr)
	if err != nil {
		t, err = time.Parse("2006-01-02 15:04:05", timeStr)
		if err != nil {
			return timeStr
		}
	}

	return t.Format("15:04:05")
}
