package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestReadBatteriesShowsAvailableAndMissingFields(t *testing.T) {
	root := t.TempDir()
	batteryDir := filepath.Join(root, "BAT0")
	chargerDir := filepath.Join(root, "usb")
	for _, dir := range []string{batteryDir, chargerDir} {
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writeTestAttribute(t, batteryDir, "type", "Battery")
	writeTestAttribute(t, batteryDir, "capacity", "73")
	writeTestAttribute(t, batteryDir, "temp", "315")
	writeTestAttribute(t, batteryDir, "voltage_now", "4125000")
	writeTestAttribute(t, chargerDir, "type", "USB")

	batteries, err := readBatteries(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(batteries) != 1 || batteries[0].name != "BAT0" {
		t.Fatalf("readBatteries() = %#v, want BAT0", batteries)
	}
	assertBatteryMetric(t, batteries[0], "Charge", "73%")
	assertBatteryMetric(t, batteries[0], "Temperature", "31.5 °C")
	assertBatteryMetric(t, batteries[0], "Voltage", "4.125 V")
	assertBatteryMetricMissing(t, batteries[0], "Health")
}

func TestReadErrorValue(t *testing.T) {
	if got := readErrorValue(fs.ErrPermission); got != "permission denied" {
		t.Fatalf("readErrorValue(permission) = %q", got)
	}
	other := errors.New("read failed")
	if got := readErrorValue(other); got != other.Error() {
		t.Fatalf("readErrorValue(other) = %q", got)
	}
}

func assertBatteryMetric(t *testing.T, battery battery, label, want string) {
	t.Helper()
	for _, metric := range battery.metrics {
		if metric.label == label {
			if metric.value != want {
				t.Errorf("%s = %q, want %q", label, metric.value, want)
			}
			return
		}
	}
	t.Errorf("metric %q is missing", label)
}

func assertBatteryMetricMissing(t *testing.T, battery battery, label string) {
	t.Helper()
	for _, metric := range battery.metrics {
		if metric.label == label {
			t.Errorf("metric %q should be omitted", label)
		}
	}
}

func writeTestAttribute(t *testing.T, dir, name, value string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(value+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}
