package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"
)

type battery struct {
	name    string
	metrics []batteryMetric
}

type batteryMetric struct {
	label string
	value string
}

type batteryAttribute struct {
	file   string
	label  string
	format func(string) (string, error)
}

var batteryAttributes = []batteryAttribute{
	{"type", "Type", textValue},
	{"present", "Present", booleanValue},
	{"status", "Status", textValue},
	{"capacity", "Charge", suffixValue("%")},
	{"capacity_level", "Capacity level", textValue},
	{"health", "Health", textValue},
	{"technology", "Technology", textValue},
	{"temp", "Temperature", scaledValue(10, "°C")},
	{"voltage_now", "Voltage", scaledValue(1_000_000, "V")},
	{"current_now", "Current", scaledValue(1_000, "mA")},
	{"power_now", "Power", scaledValue(1_000, "mW")},
	{"charge_now", "Charge now", scaledValue(1_000, "mAh")},
	{"charge_full", "Charge full", scaledValue(1_000, "mAh")},
	{"charge_full_design", "Charge design", scaledValue(1_000, "mAh")},
	{"energy_now", "Energy now", scaledValue(1_000, "mWh")},
	{"energy_full", "Energy full", scaledValue(1_000, "mWh")},
	{"energy_full_design", "Energy design", scaledValue(1_000, "mWh")},
	{"cycle_count", "Cycles", integerValue},
	{"time_to_empty_now", "Time to empty", durationValue},
	{"time_to_full_now", "Time to full", durationValue},
	{"manufacturer", "Manufacturer", textValue},
	{"model_name", "Model", textValue},
	{"serial_number", "Serial", textValue},
}

func newBatteryCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "battery",
		Short: "Show battery status from power-supply sysfs",
		Args:  cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			batteries, err := readBatteries("/sys/class/power_supply")
			if err != nil {
				return err
			}
			out := command.OutOrStdout()
			for index, battery := range batteries {
				if len(batteries) > 1 {
					if index > 0 {
						fmt.Fprintln(out)
					}
					fmt.Fprintf(out, "%s\n", battery.name)
				}
				table := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
				for _, metric := range battery.metrics {
					fmt.Fprintf(table, "%s:\t%s\n", metric.label, metric.value)
				}
				if err := table.Flush(); err != nil {
					return err
				}
			}
			return nil
		},
	}
}

func readBatteries(root string) ([]battery, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		if errors.Is(err, fs.ErrPermission) {
			return []battery{readBattery(filepath.Join(root, "battery"), "battery")}, nil
		}
		return nil, fmt.Errorf("read power supplies: %w", err)
	}
	var batteries []battery
	for _, entry := range entries {
		dir := filepath.Join(root, entry.Name())
		supplyType, err := readText(filepath.Join(dir, "type"))
		if err != nil || supplyType != "Battery" {
			continue
		}
		batteries = append(batteries, readBattery(dir, entry.Name()))
	}
	if len(batteries) == 0 {
		return nil, errors.New("no batteries in power-supply sysfs")
	}
	return batteries, nil
}

func readBattery(dir, name string) battery {
	item := battery{name: name}
	for _, attribute := range batteryAttributes {
		raw, err := readText(filepath.Join(dir, attribute.file))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			item.metrics = append(item.metrics, batteryMetric{label: attribute.label, value: readErrorValue(err)})
			continue
		}
		value, err := attribute.format(raw)
		if err != nil {
			value = "invalid value: " + err.Error()
		}
		item.metrics = append(item.metrics, batteryMetric{label: attribute.label, value: value})
	}
	return item
}

func readErrorValue(err error) string {
	switch {
	case errors.Is(err, fs.ErrPermission):
		return "permission denied"
	default:
		return err.Error()
	}
}

func textValue(value string) (string, error) { return value, nil }

func suffixValue(suffix string) func(string) (string, error) {
	return func(value string) (string, error) { return value + suffix, nil }
}

func booleanValue(value string) (string, error) {
	switch value {
	case "0":
		return "no", nil
	case "1":
		return "yes", nil
	default:
		return "", fmt.Errorf("expected 0 or 1, got %q", value)
	}
}

func integerValue(value string) (string, error) {
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(parsed, 10), nil
}

func scaledValue(divisor float64, unit string) func(string) (string, error) {
	return func(value string) (string, error) {
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return "", err
		}
		formatted := strconv.FormatFloat(float64(parsed)/divisor, 'f', -1, 64)
		return formatted + " " + unit, nil
	}
}

func durationValue(value string) (string, error) {
	seconds, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
	if err != nil {
		return "", err
	}
	return (time.Duration(seconds) * time.Second).String(), nil
}
