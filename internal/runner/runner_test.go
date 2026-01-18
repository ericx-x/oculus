package runner

import (
	"testing"
)

type Cases struct {
	cmd []string
}

func TestRunner(t *testing.T) {
	c := []Cases{
		{cmd: []string{"ls", "-la"}},
		{cmd: []string{"go", "version"}},
	}

	for _, com := range c {
		if err := Run(com.cmd); err != nil {
			t.Error(err)
		}
	}
}
