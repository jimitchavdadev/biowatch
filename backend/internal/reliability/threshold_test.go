package reliability

import (
	"testing"
	"time"
)

func TestEvaluateTelemetry(t *testing.T) {
	ok := EvaluateTelemetry(37.5, 42.0, 2.1, 4.5)
	if ok.Alert {
		t.Fatalf("expected no alert, got %+v", ok)
	}

	warn := EvaluateTelemetry(43.5, 42.0, 2.1, 4.5)
	if !warn.Alert || warn.Severity != "WARNING" {
		t.Fatalf("expected WARNING, got %+v", warn)
	}

	crit := EvaluateTelemetry(50.0, 42.0, 6.0, 4.5)
	if !crit.Alert || crit.Severity != "CRITICAL" {
		t.Fatalf("expected CRITICAL, got %+v", crit)
	}
}

func TestPreventiveMaintenanceAndAvailability(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	if !IsPreventiveMaintenanceDue(now.Add(-95*24*time.Hour), 90, now) {
		t.Fatal("expected PM to be due after 95 days")
	}
	if IsPreventiveMaintenanceDue(now.Add(-20*24*time.Hour), 90, now) {
		t.Fatal("expected PM not to be due after 20 days")
	}
	if got := ComputeAvailabilityPercent(5, 4); got != 80.0 {
		t.Fatalf("expected 80.0%% availability, got %.1f%%", got)
	}
}
