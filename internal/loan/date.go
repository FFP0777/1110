package loan

import "time"

// 是否該月最後一天
func isEndOfMonth(d time.Time) bool {
	return d.Day() == lastDayOfMonth(d.Year(), d.Month(), d.Location())
}

// 該月最後一天的日數
func lastDayOfMonth(y int, m time.Month, loc *time.Location) int {
	return time.Date(y, m+1, 0, 0, 0, 0, 0, loc).Day()
}

// 以「錨點日 base」遞增月份：
// - 若 base 為月底,目標月一律取月底
// - 否則取 min(base 的日, 目標月最後一天)
func AddMonthsAnchored(base time.Time, months int) time.Time {
	loc := base.Location()
	anchorEOM := isEndOfMonth(base)
	anchorDay := base.Day()

	targetFirst := time.Date(base.Year(), base.Month(), 1, base.Hour(), base.Minute(), base.Second(), base.Nanosecond(), loc).
		AddDate(0, months, 0)

	targetLast := lastDayOfMonth(targetFirst.Year(), targetFirst.Month(), loc)

	day := anchorDay
	if anchorEOM || anchorDay > targetLast {
		day = targetLast
	}
	return time.Date(targetFirst.Year(), targetFirst.Month(), day, base.Hour(), base.Minute(), base.Second(), base.Nanosecond(), loc)
}

// 相容 YYYY-MM-DD 與 YYYY/MM/DD
func ParseFlexibleDate(s string, loc *time.Location) (time.Time, error) {
	layouts := []string{"2006-01-02", "2006/01/02"}
	var t time.Time
	var err error
	for _, layout := range layouts {
		t, err = time.ParseInLocation(layout, s, loc)
		if err == nil {
			return t, nil
		}
	}
	return time.Time{}, err
}
