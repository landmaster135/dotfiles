package usecases

import (
	"testing"

	"github.com/landmaster135/devbox/internal/mcp_infra_official/infrastructures"
)

func TestService_NewService_DefaultAndInjected(t *testing.T) {
	if NewService(nil).Official() == nil {
		t.Fatal("default adapter is nil")
	}
	want := infrastructures.NewAdapter()
	if got := NewService(want).Official(); got != want {
		t.Fatal("injected adapter was not retained")
	}
}
