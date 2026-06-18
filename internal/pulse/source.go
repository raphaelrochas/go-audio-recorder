package pulse

import (
	"fmt"
	"os/exec"
	"strings"
)

type Source struct {
	ID     string
	Name   string
	Driver string
	Sample string
	State  string
}

func ListMonitor() ([]Source, error) {
	cmd := exec.Command("pactl", "list", "short", "sources")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("pactl command failed: %w", err)
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	var monitors []Source

	for _, line := range lines {
		if line == "" {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) < 5 {
			continue
		}

		id := strings.TrimSpace(fields[0])
		name := strings.TrimSpace(fields[1])
		desc := strings.TrimSpace(fields[2])
		sample := strings.TrimSpace(fields[3])
		state := strings.TrimSpace(fields[4])

		if strings.Contains(name, ".monitor") {
			monitors = append(monitors, Source{
				ID:     id,
				Name:   name,
				Driver: desc,
				Sample: sample,
				State:  state,
			})
		}
	}

	if len(monitors) == 0 {
		return nil, fmt.Errorf("no sources found")
	}
	return monitors, nil
}
