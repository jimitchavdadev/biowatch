package reliability

import (
	"fmt"
	"math"
	"time"
)

type ThresholdResult struct {
	Alert    bool
	Severity string
	Message  string
}

func EvaluateTelemetry(tempC, maxTempC, vibration, maxVibration float64) ThresholdResult {
	if tempC > maxTempC*1.15 || vibration > maxVibration*1.25 {
		return ThresholdResult{
			Alert:    true,
			Severity: "CRITICAL",
			Message:  fmt.Sprintf("Critical threshold breach: temp=%.1fC (max %.1fC), vib=%.2fmm/s (max %.2f)", tempC, maxTempC, vibration, maxVibration),
		}
	}
	if tempC > maxTempC || vibration > maxVibration {
		return ThresholdResult{
			Alert:    true,
			Severity: "WARNING",
			Message:  fmt.Sprintf("Warning threshold breach: temp=%.1fC (max %.1fC), vib=%.2fmm/s (max %.2f)", tempC, maxTempC, vibration, maxVibration),
		}
	}
	return ThresholdResult{Alert: false}
}

func IsPreventiveMaintenanceDue(lastPM time.Time, intervalDays int, now time.Time) bool {
	dueAt := lastPM.Add(time.Duration(intervalDays) * 24 * time.Hour)
	return !now.Before(dueAt)
}

func ComputeAvailabilityPercent(totalDevices, onlineDevices int) float64 {
	if totalDevices <= 0 {
		return 100.0
	}
	pct := (float64(onlineDevices) / float64(totalDevices)) * 100.0
	return math.Round(pct*10) / 10
}
