package main

import (
	"strings"
	"testing"
)

func TestCPUCommandRejectsInvalidInterval(t *testing.T) {
	command := newRootCommand()
	command.SetArgs([]string{"cpu", "--interval", "0s"})
	command.SetOut(&strings.Builder{})

	err := command.Execute()
	if err == nil || !strings.Contains(err.Error(), "interval must be positive") {
		t.Fatalf("Execute() error = %v, want invalid interval error", err)
	}
}

func TestBusyPercent(t *testing.T) {
	tests := []struct {
		name                string
		before, after, wall uint64
		want                float64
	}{
		{"half busy", 100, 600, 1000, 50},
		{"fully busy", 100, 100, 1000, 100},
		{"idle counter exceeds wall due to timing", 0, 1001, 1000, 0},
		{"counter reset", 100, 10, 1000, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := busyPercent(tt.before, tt.after, tt.wall); got != tt.want {
				t.Fatalf("busyPercent() = %v, want %v", got, tt.want)
			}
		})
	}
}
