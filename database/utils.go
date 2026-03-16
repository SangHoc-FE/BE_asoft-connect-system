package database

import (
	"strings"
	"time"
)

func getString(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func getFloat(p *float64) float64 {
	if p == nil {
		return 0.0
	}
	return *p
}

// formatToRFC3339 chuyển đổi ngày từ định dạng VN (2025-12-22 15:18:30) sang UTC RFC3339
func formatToRFC3339(dateStr string) string {
	if dateStr == "" {
		return ""
	}

	// Chuẩn hóa dấu gạch chéo thành dấu gạch ngang nếu có
	dateStr = strings.ReplaceAll(dateStr, "/", "-")

	// Layout định dạng đầu vào (VN UTC+7)
	// Hỗ trợ cả có và không có phần nghìn giây
	layout := "2006-01-02 15:04:05"
	if len(dateStr) > 19 {
		layout = "2006-01-02 15:04:05.000"
	}

	// Múi giờ Việt Nam (UTC+7)
	loc := time.FixedZone("Asia/Ho_Chi_Minh", 7*60*60)

	t, err := time.ParseInLocation(layout, dateStr, loc)
	if err != nil {
		// Trả về giá trị gốc nếu không parse được
		return dateStr
	}

	// Chuyển sang UTC và format theo dạng 2006-01-02T15:04:05.000Z
	return t.UTC().Format("2006-01-02T15:04:05.000Z")
}
