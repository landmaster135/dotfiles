package assesssmart

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/landmaster135/devbox/internal/disk_health/domain"
	"github.com/landmaster135/devbox/internal/disk_health/infrastructures/filesystem"
	"github.com/landmaster135/devbox/internal/disk_health/usecases/operations/assess_smart/nvme"
	"github.com/landmaster135/devbox/internal/disk_health/usecases/operations/assess_smart/sata"
)

var sataAttributePattern = regexp.MustCompile(`(?m)^\s*\d+\s+\S+\s+0x[0-9a-fA-F]+\s+\d+\s+\d+\s+\d+\s+\S+\s+\S+\s+\S+\s+\S+`)

type Service struct {
	fileSystem filesystem.Repository
}

func NewService(fileSystem filesystem.Repository) *Service {
	return &Service{
		fileSystem: fileSystem,
	}
}

func (s *Service) Execute(srcFile string, outputJSON bool, verbose bool) (string, error) {
	content, err := s.fileSystem.ReadFile(srcFile)
	if err != nil {
		return "", fmt.Errorf("SMART情報ファイルの読み込みに失敗しました: %w", err)
	}

	text := string(content)
	if strings.TrimSpace(text) == "" {
		return "", fmt.Errorf("SMART情報が空です")
	}
	hasNVMe := strings.Contains(text, "SMART/Health Information (NVMe Log")
	hasSATA := strings.Contains(text, "Vendor Specific SMART Attributes with Thresholds:") || strings.Contains(text, "ID# ATTRIBUTE_NAME") || sataAttributePattern.MatchString(text)
	var assessment domain.Assessment
	switch {
	case hasNVMe && !hasSATA:
		assessment, err = nvme.Evaluate(text)
	case hasSATA && !hasNVMe:
		assessment, err = sata.Evaluate(text)
	default:
		assessment = domain.Assessment{Status: domain.StatusUnknown, Score: 0, Summary: "SMART形式を特定できません（不明または複数形式が混在）。"}
	}
	if err != nil {
		return "", err
	}
	if outputJSON {
		return s.FormatJSON(assessment, verbose)
	}
	return s.FormatText(assessment, verbose), nil
}
