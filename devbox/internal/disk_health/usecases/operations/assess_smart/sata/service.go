package sata

import "github.com/landmaster135/devbox/internal/disk_health/domain"

type Service struct{}

func NewService() *Service { return &Service{} }

// Evaluate parses and assesses a SATA SMART report.
func Evaluate(content string) (domain.Assessment, error) {
	s := NewService()
	report, err := s.ParseSmartReport(content)
	if err != nil {
		return domain.Assessment{}, err
	}
	return s.AssessReport(report), nil
}
