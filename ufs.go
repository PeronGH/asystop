package main

import (
	"errors"
	"fmt"
	"io/fs"
	"strconv"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

var ufsAttributes = []sysfsAttribute{
	{"string_descriptors/manufacturer_name", "Manufacturer", textValue},
	{"string_descriptors/product_name", "Product", textValue},
	{"string_descriptors/product_revision", "Revision", textValue},
	{"device_descriptor/specification_version", "UFS version", ufsVersionValue},
	{"device_descriptor/manufacturer_id", "Manufacturer ID", textValue},
	{"device_descriptor/manufacturing_date", "Manufacturing date", textValue},
	{"geometry_descriptor/raw_device_capacity", "Raw capacity", ufsCapacityValue},
	{"health_descriptor/eol_info", "Pre-EOL status", ufsEOLValue},
	{"health_descriptor/life_time_estimation_a", "Lifetime A", ufsLifetimeValue},
	{"health_descriptor/life_time_estimation_b", "Lifetime B", ufsLifetimeValue},
	{"power_info/gear", "Gear", textValue},
	{"power_info/lane", "Lanes", textValue},
	{"power_info/mode", "Power mode", textValue},
	{"power_info/rate", "Rate", textValue},
	{"power_info/link_state", "Link state", textValue},
}

func newUFSCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "ufs",
		Short: "Show UFS device identity, health, and link status",
		Args:  cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			metrics := readUFS("/sys/class/scsi_host/host0/device/..")
			table := tabwriter.NewWriter(command.OutOrStdout(), 0, 0, 2, ' ', 0)
			for _, metric := range metrics {
				fmt.Fprintf(table, "%s:\t%s\n", metric.label, metric.value)
			}
			return table.Flush()
		},
	}
}

func readUFS(root string) []batteryMetric {
	metrics := make([]batteryMetric, 0, len(ufsAttributes))
	for _, attribute := range ufsAttributes {
		raw, err := readText(root + "/" + attribute.file)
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

func ufsVersionValue(value string) (string, error) {
	version, err := strconv.ParseUint(value, 0, 16)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%d.%d", version>>8, (version>>4)&0xf), nil
}

func ufsCapacityValue(value string) (string, error) {
	blocks, err := strconv.ParseUint(value, 0, 64)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%.2f GB", float64(blocks)*512/1_000_000_000), nil
}

func ufsEOLValue(value string) (string, error) {
	level, err := strconv.ParseUint(value, 0, 8)
	if err != nil {
		return "", err
	}
	description := map[uint64]string{1: "normal", 2: "warning", 3: "urgent"}[level]
	if description == "" {
		return value, nil
	}
	return fmt.Sprintf("%s (%s)", value, description), nil
}

func ufsLifetimeValue(value string) (string, error) {
	level, err := strconv.ParseUint(value, 0, 8)
	if err != nil {
		return "", err
	}
	switch {
	case level == 0:
		return value + " (not reported)", nil
	case level <= 10:
		return fmt.Sprintf("%s (%d–%d%% used)", value, (level-1)*10, level*10), nil
	case level == 11:
		return value + " (exceeded estimated lifetime)", nil
	default:
		return value + " (reserved value)", nil
	}
}
