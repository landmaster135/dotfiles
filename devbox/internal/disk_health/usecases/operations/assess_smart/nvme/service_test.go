package nvme

import (
	"math"
	"strings"
	"testing"

	"github.com/landmaster135/devbox/internal/disk_health/domain"
)

const sample = `Model Number: Example NVMe
Serial Number: example
SMART overall-health self-assessment test result: PASSED
SMART/Health Information (NVMe Log 0x02, NSID 0xffffffff)
Critical Warning: 0x00
Temperature: 40 Celsius
Available Spare: 100%
Available Spare Threshold: 10%
Percentage Used: 7%
Media and Data Integrity Errors: 0
Error Information Log Entries: 0
Power On Hours: 14,200
Power Cycles: 685
Data Units Read: 363,950,817 [186 TB]
Data Units Written: 135,140,063 [69.1 TB]
Temperature Sensor 1: 80 Celsius
`

func TestEvaluate_StatusAndMissing(t *testing.T) {
	tests := []struct {
		name, input string
		status      domain.Status
		missing     bool
	}{
		{"healthy", sample, domain.StatusHealthy, false},
		{"critical warning", strings.Replace(sample, "0x00", "0x01", 1), domain.StatusCritical, false},
		{"spare below threshold", strings.Replace(sample, "Available Spare: 100%", "Available Spare: 9%", 1), domain.StatusCritical, false},
		{"spare at threshold", strings.Replace(sample, "Available Spare: 100%", "Available Spare: 10%", 1), domain.StatusHealthy, false},
		{"media error", strings.Replace(sample, "Integrity Errors: 0", "Integrity Errors: 1", 1), domain.StatusWarning, false},
		{"used", strings.Replace(sample, "Used: 7%", "Used: 100%", 1), domain.StatusWarning, false},
		{"hot", strings.Replace(sample, "Temperature: 40", "Temperature: 60", 1), domain.StatusCritical, false},
		{"warm", strings.Replace(sample, "Temperature: 40", "Temperature: 50", 1), domain.StatusWarning, false},
		{"missing", strings.Replace(sample, "Critical Warning: 0x00", "Critical Warning: -", 1), domain.StatusUnknown, true},
		{"invalid", strings.Replace(sample, "Used: 7%", "Used: 12,34%", 1), domain.StatusUnknown, true},
		{"negative", strings.Replace(sample, "Used: 7%", "Used: -1%", 1), domain.StatusUnknown, true},
		{"critical and missing", strings.Replace(strings.Replace(sample, "PASSED", "FAILED", 1), "Critical Warning: 0x00", "Critical Warning: -", 1), domain.StatusCritical, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			a, err := Evaluate(tc.input)
			if err != nil {
				t.Fatal(err)
			}
			if a.Status != tc.status {
				t.Fatalf("status = %s, want %s: %+v", a.Status, tc.status, a)
			}
			if tc.missing && !strings.Contains(a.Summary+findingsText(a.Findings), "不足") && !strings.Contains(findingsText(a.Findings), "未取得") {
				t.Fatal("missing information not reported")
			}
		})
	}
}

func findingsText(findings []domain.Finding) string {
	var s string
	for _, f := range findings {
		s += f.Message
	}
	return s
}

func TestEvaluate_Values(t *testing.T) {
	a, err := Evaluate(sample)
	if err != nil {
		t.Fatal(err)
	}
	if a.Model != "Example NVMe" || *a.DiskInfo.PowerOnHours != 14200 || *a.DiskInfo.TemperatureCelsius != 40 || *a.DiskInfo.TotalBytesRead != 363950817*512000 {
		t.Fatalf("unexpected result: %+v %+v", a, a.DiskInfo)
	}
	if _, err := Evaluate("  "); err == nil {
		t.Fatal("empty input accepted")
	}
	units := int64(math.MaxInt64/512000 + 1)
	if bytesFromUnits(&units) != nil {
		t.Fatal("overflow accepted")
	}
	if parseNumber("9999999999999999999999999") != nil {
		t.Fatal("overflow number accepted")
	}
}
