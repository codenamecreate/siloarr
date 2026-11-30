package calendar

import (
	"testing"
	"time"

	"github.com/codenamecreate/siloarr/internal/config"
)

func TestWindowFromSettingsInclusiveLastDay(t *testing.T) {
	settings := config.DefaultSettings()
	settings.Options.HorizonDays = 14
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	start, end := WindowFromSettings(settings, now)
	if start.Format("2006-01-02") != "2026-06-01" {
		t.Fatalf("start: %s", start)
	}
	if end.Format("2006-01-02") != "2026-06-14" {
		t.Fatalf("end day: %s", end)
	}
	if end.Hour() != 23 || end.Minute() != 59 {
		t.Fatalf("end should be end of day: %v", end)
	}
}