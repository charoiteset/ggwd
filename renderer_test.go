package ggwd_test

import (
	"errors"
	"testing"

	"github.com/ironpark/ggwd"
)

func TestRunRequiresRenderer(t *testing.T) {
	for _, opts := range []*ggwd.RunOptions{nil, {}} {
		if err := ggwd.Run(nil, opts); !errors.Is(err, ggwd.ErrNoRenderer) {
			t.Errorf("Run with options %+v returned %v, want ErrNoRenderer", opts, err)
		}
	}
}
