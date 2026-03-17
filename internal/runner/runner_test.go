package runner

import (
	"context"
	"testing"
)

type Cases struct {
	cmd []string
}

var ctx context.Context

func TestRunner(t *testing.T) {
	c := []Cases{
		{cmd: []string{"ls", "-la"}},
		{cmd: []string{"go", "version"}},
	}

	for _, cmd := range c {
		if err := Run(ctx, cmd.cmd); err != nil {
			t.Error(err)
		}
	}
}
