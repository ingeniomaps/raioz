package app

import (
	"context"
	"testing"
)

func TestDownUseCase_stopProxy_NilManager(t *testing.T) {
	uc := NewDownUseCase(&Dependencies{})
	uc.stopProxy(context.Background(), DownOptions{})
}
