package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadBatteries(t *testing.T) {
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
	want := []batteryMetric{
		{label: "Charge", value: "73%"},
		{label: "Temperature", value: "31.5 °C"},
		{label: "Voltage", value: "4.125 V"},
	}
	if len(batteries[0].metrics) != len(want) {
		t.Fatalf("metrics = %#v, want %#v", batteries[0].metrics, want)
	}
	for index := range want {
		if batteries[0].metrics[index] != want[index] {
			t.Errorf("metric %d = %#v, want %#v", index, batteries[0].metrics[index], want[index])
		}
	}
}

func writeTestAttribute(t *testing.T, dir, name, value string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(value+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}
