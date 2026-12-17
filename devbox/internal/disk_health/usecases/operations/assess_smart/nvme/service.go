package nvme

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/landmaster135/devbox/internal/disk_health/domain"
)

var numberPattern = regexp.MustCompile(`^(0[xX][0-9a-fA-F]+|[0-9]+(?:,[0-9]{3})*)(?:\s|%|$)`)

// Evaluate parses and assesses a smartctl NVMe report.
func Evaluate(content string) (domain.Assessment, error) {
	if strings.TrimSpace(content) == "" {
		return domain.Assessment{}, fmt.Errorf("SMART情報が空です")
	}
	a := domain.Assessment{NVMeInfo: &domain.NVMeInfo{}, DiskInfo: &domain.DiskInfo{}}
	n := a.NVMeInfo
	d := a.DiskInfo
	for _, line := range strings.Split(content, "\n") {
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		value = strings.TrimSpace(value)
		switch strings.TrimSpace(key) {
		case "Model Number":
			a.Model = value
		case "Serial Number":
			a.SerialNumber = value
		case "SMART overall-health self-assessment test result":
			a.OverallHealth = strings.ToUpper(value)
		case "Critical Warning":
			n.CriticalWarning = parseNumber(value)
		case "Temperature":
			d.TemperatureCelsius = parseNumber(value)
		case "Available Spare":
			n.AvailableSpare = parseNumber(value)
		case "Available Spare Threshold":
			n.AvailableSpareThreshold = parseNumber(value)
		case "Percentage Used":
			n.PercentageUsed = parseNumber(value)
		case "Media and Data Integrity Errors":
			n.MediaErrors = parseNumber(value)
		case "Error Information Log Entries":
			n.ErrorLogEntries = parseNumber(value)
		case "Data Units Read":
			n.DataUnitsRead = parseNumber(value)
		case "Data Units Written":
			n.DataUnitsWritten = parseNumber(value)
		case "Power On Hours":
			d.PowerOnHours = parseNumber(value)
		case "Power Cycles":
			d.PowerCycleCount = parseNumber(value)
		}
	}
	d.TotalBytesRead = bytesFromUnits(n.DataUnitsRead)
	d.TotalBytesWritten = bytesFromUnits(n.DataUnitsWritten)
	assess(&a)
	return a, nil
}

func parseNumber(value string) *int64 {
	m := numberPattern.FindStringSubmatch(value)
	if m == nil {
		return nil
	}
	s := strings.ReplaceAll(m[1], ",", "")
	base := 10
	if strings.HasPrefix(s, "0x") || strings.HasPrefix(s, "0X") {
		base = 0
	}
	v, err := strconv.ParseInt(s, base, 64)
	if err != nil || v < 0 {
		return nil
	}
	return &v
}

func bytesFromUnits(units *int64) *int64 {
	if units == nil || *units > math.MaxInt64/512000 {
		return nil
	}
	v := *units * 512000
	return &v
}

func assess(a *domain.Assessment) {
	n := a.NVMeInfo
	missing := []string{}
	if a.OverallHealth != "PASSED" && !strings.Contains(a.OverallHealth, "FAILED") {
		missing = append(missing, "overall_health")
	}
	for _, item := range []struct {
		name  string
		value *int64
	}{
		{"critical_warning", n.CriticalWarning}, {"available_spare", n.AvailableSpare},
		{"available_spare_threshold", n.AvailableSpareThreshold}, {"percentage_used", n.PercentageUsed},
		{"media_and_data_integrity_errors", n.MediaErrors},
	} {
		if item.value == nil {
			missing = append(missing, item.name)
		}
	}
	add := func(severity domain.Severity, name string, value int64, message string) {
		a.Findings = append(a.Findings, domain.Finding{Severity: severity, AttributeName: name, RawValue: value, Message: message})
	}
	if strings.Contains(a.OverallHealth, "FAILED") {
		add(domain.SeverityCritical, "overall_health", 0, "SMART全体ヘルスがFAILEDです")
	}
	if n.CriticalWarning != nil && *n.CriticalWarning != 0 {
		add(domain.SeverityCritical, "critical_warning", *n.CriticalWarning, "NVMe Critical Warningを検出しました")
	}
	if n.AvailableSpare != nil && n.AvailableSpareThreshold != nil && *n.AvailableSpare < *n.AvailableSpareThreshold {
		add(domain.SeverityCritical, "available_spare", *n.AvailableSpare, "予備領域がしきい値を下回っています")
	}
	if n.MediaErrors != nil && *n.MediaErrors > 0 {
		add(domain.SeverityWarning, "media_and_data_integrity_errors", *n.MediaErrors, "累積メディア・データ整合性エラーを検出しました")
	}
	if n.PercentageUsed != nil && *n.PercentageUsed >= 100 {
		add(domain.SeverityWarning, "percentage_used", *n.PercentageUsed, "推定耐久性の上限に達しています")
	}
	if t := a.DiskInfo.TemperatureCelsius; t != nil && *t >= 60 {
		add(domain.SeverityCritical, "temperature_celsius", *t, "ディスク温度が危険域です")
	} else if t != nil && *t >= 50 {
		add(domain.SeverityWarning, "temperature_celsius", *t, "ディスク温度が高めです")
	}
	a.Status, a.Score, a.Summary = domain.StatusHealthy, 100, "SMART情報に重大な問題は見つかりませんでした。"
	if len(missing) > 0 {
		a.Status, a.Score, a.Summary = domain.StatusUnknown, 0, "SMART情報が不足しているため健康度を判定できません。"
		a.Findings = append(a.Findings, domain.Finding{Severity: domain.SeverityInfo, Message: "未取得または不正な必須項目: " + strings.Join(missing, ", ")})
	}
	for _, f := range a.Findings {
		if f.Severity == domain.SeverityCritical {
			a.Status, a.Score, a.Summary = domain.StatusCritical, 20, "重大なNVMe SMART指標を検出しました。"
			break
		}
		if f.Severity == domain.SeverityWarning {
			a.Status, a.Score, a.Summary = domain.StatusWarning, 60, "注意が必要なNVMe SMART指標を検出しました。"
		}
	}
	if len(missing) > 0 && a.Status != domain.StatusUnknown {
		a.Summary += " 必須情報が不足しているため完全な評価はできません。"
	}
}
