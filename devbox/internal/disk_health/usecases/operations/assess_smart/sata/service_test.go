package sata

import (
	"strings"
	"testing"

	"github.com/landmaster135/devbox/internal/disk_health/domain"
)

func TestEvaluate_SATAAndIncomplete(t *testing.T) {
	const report = `SMART overall-health self-assessment test result: PASSED
ID# ATTRIBUTE_NAME FLAG VALUE WORST THRESH TYPE UPDATED WHEN_FAILED RAW_VALUE
197 Current_Pending_Sector 0x0012 100 100 000 Old_age Always - 0
`
	for _, tc := range []struct {
		name, input string
		status      domain.Status
	}{
		{"healthy", report, domain.StatusHealthy},
		{"pending sector", strings.Replace(report, "Always - 0", "Always - 1", 1), domain.StatusCritical},
		{"missing health", strings.Replace(report, "PASSED", "", 1), domain.StatusUnknown},
		{"failed without attributes", "SMART overall-health self-assessment test result: FAILED\n", domain.StatusCritical},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Evaluate(tc.input)
			if err != nil || got.Status != tc.status {
				t.Fatalf("got %s, error %v; want %s", got.Status, err, tc.status)
			}
		})
	}
}
