package main

import (
	"errors"
	"fmt"
	"io/fs"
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

type sysfsAttribute struct {
	file   string
	label  string
	format func(string) (string, error)
}

var batteryAttributes = []sysfsAttribute{
	{"type", "Type", textValue},
	{"present", "Present", booleanValue},
	{"status", "Status", textValue},
	{"capacity", "Charge", suffixValue("%")},
	{"capacity_level", "Capacity level", textValue},
	{"charge_type", "Charge type", textValue},
	{"health", "Health", textValue},
	{"technology", "Technology", textValue},
	{"temp", "Temperature", scaledValue(10, "°C")},
	{"voltage_now", "Voltage", scaledValue(1_000_000, "V")},
	{"current_now", "Current", scaledValue(1_000, "mA")},
	{"power_now", "Power", scaledValue(1_000, "mW")},
	{"power_avg", "Average power", scaledValue(1_000, "mW")},
	{"charge_now", "Charge now", scaledValue(1_000, "mAh")},
	{"charge_counter", "Charge counter", scaledValue(1_000, "mAh")},
	{"charge_full", "Charge full", scaledValue(1_000, "mAh")},
	{"charge_full_design", "Charge design", scaledValue(1_000, "mAh")},
	{"energy_now", "Energy now", scaledValue(1_000, "mWh")},
	{"energy_full", "Energy full", scaledValue(1_000, "mWh")},
	{"energy_full_design", "Energy design", scaledValue(1_000, "mWh")},
	{"cycle_count", "Cycles", integerValue},
	{"time_to_empty_now", "Time to empty", durationValue},
	{"time_to_empty_avg", "Average time to empty", durationValue},
	{"time_to_full_now", "Time to full", durationValue},
	{"time_to_full_avg", "Average time to full", durationValue},
	{"manufacturer", "Manufacturer", textValue},
	{"model_name", "Model", textValue},
	{"serial_number", "Serial", textValue},
	{"voltage_min", "Minimum voltage", scaledValue(1_000_000, "V")},
	{"voltage_max", "Maximum voltage", scaledValue(1_000_000, "V")},
	{"voltage_ocv", "Open-circuit voltage", scaledValue(1_000_000, "V")},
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
	return []battery{readBattery(filepath.Join(root, "battery"), "battery")}, nil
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
