package main

import (
	"errors"
	"fmt"
	"io"
	"testing"

	"github.com/vchrisb/tanvil/internal/cluster"
)

func TestReportExitStatus(t *testing.T) {
	for name, tt := range map[string]struct {
		err  error
		want int
	}{
		"success":        {nil, 0},
		"cancelled":      {fmt.Errorf("%w: no input available", cluster.ErrCancelled), 1},
		"input required": {cluster.ErrInputRequired, 1},
		"pods not ready": {cluster.ErrPodsNotReady, 1},
		"drift":          {cluster.ErrDrift, 1},
		"changes":        {fmt.Errorf("%w on 1 node(s)", cluster.ErrChanges), 2},
		"other":          {errors.New("boom"), 1},
	} {
		if got := report(io.Discard, tt.err); got != tt.want {
			t.Errorf("%s: exit status %d, want %d", name, got, tt.want)
		}
	}
}
