package main

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

var chargerAttributes = []sysfsAttribute{
	{"online", "Online", booleanValue},
	{"usb_type", "USB type", selectedValue},
	{"voltage_now", "Voltage", scaledValue(1_000_000, "V")},
	{"voltage_max", "Maximum voltage", scaledValue(1_000_000, "V")},
	{"current_now", "Current", scaledValue(1_000_000, "A")},
	{"current_max", "Maximum current", scaledValue(1_000_000, "A")},
	{"input_current_limit", "Input current limit", scaledValue(1_000_000, "A")},
	{"temp", "Temperature", scaledValue(1, "°C")},
}

var typeCAttributes = []struct {
	path      string
	attribute sysfsAttribute
}{
	{"/sys/class/typec/port0", sysfsAttribute{"power_role", "Power role", selectedValue}},
	{"/sys/class/typec/port0", sysfsAttribute{"data_role", "Data role", selectedValue}},
	{"/sys/class/typec/port0", sysfsAttribute{"power_operation_mode", "PD mode", textValue}},
	{"/sys/class/typec/port0", sysfsAttribute{"usb_power_delivery_revision", "PD revision", textValue}},
	{"/sys/class/typec/port0", sysfsAttribute{"usb_typec_revision", "Type-C revision", textValue}},
	{"/sys/class/typec/port0/port0-partner", sysfsAttribute{"accessory_mode", "Accessory mode", textValue}},
}

func newChargerCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "charger",
		Short: "Show Qualcomm USB charger and negotiation status",
		Args:  cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			metrics := readCharger("/sys/class/power_supply/usb")
			table := tabwriter.NewWriter(command.OutOrStdout(), 0, 0, 2, ' ', 0)
			for _, metric := range metrics {
				fmt.Fprintf(table, "%s:\t%s\n", metric.label, metric.value)
			}
			return table.Flush()
		},
	}
}

func selectedValue(value string) (string, error) {
	for _, field := range strings.Fields(value) {
		if strings.HasPrefix(field, "[") && strings.HasSuffix(field, "]") {
			return strings.Trim(field, "[]"), nil
		}
	}
	return value, nil
}

func readCharger(root string) []batteryMetric {
	metrics := make([]batteryMetric, 0, len(chargerAttributes))
	for _, attribute := range chargerAttributes {
		raw, err := readText(filepath.Join(root, attribute.file))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			metrics = append(metrics, batteryMetric{label: attribute.label, value: readErrorValue(err)})
			continue
		}
		value, err := attribute.format(raw)
		if err != nil {
			value = "invalid value: " + err.Error()
		}
		metrics = append(metrics, batteryMetric{label: attribute.label, value: value})
	}
	for _, item := range typeCAttributes {
		attribute := item.attribute
		raw, err := readText(filepath.Join(item.path, attribute.file))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			metrics = append(metrics, batteryMetric{label: attribute.label, value: readErrorValue(err)})
			continue
		}
		value, err := attribute.format(raw)
		if err != nil {
			value = "invalid value: " + err.Error()
		}
		metrics = append(metrics, batteryMetric{label: attribute.label, value: value})
	}
	return metrics
}
