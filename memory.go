package main

import (
	"errors"
	"fmt"
	"io/fs"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

type memoryField struct {
	path   string
	label  string
	format func(string) (string, error)
}

var memoryFields = []memoryField{
	{"/proc/meminfo", "Total memory", totalMemoryValue},
	{"/sys/devices/system/cpu/bus_dcvs/DDR/cur_freq", "DDR frequency", ddrFrequencyValue},
	{"/sys/devices/system/cpu/bus_dcvs/DDR/hw_min_freq", "Minimum DDR frequency", ddrFrequencyValue},
	{"/sys/devices/system/cpu/bus_dcvs/DDR/hw_max_freq", "Maximum DDR frequency", ddrFrequencyValue},
	{"/sys/devices/system/cpu/bus_dcvs/DDR/31091000.qcom,bwmon-ddr/cur_freq", "Bandwidth monitor vote", ddrFrequencyValue},
	{"/sys/devices/system/cpu/bus_dcvs/DDR/soc:qcom,memlat:ddr:gold/cur_freq", "Gold memlat vote", ddrFrequencyValue},
	{"/sys/devices/system/cpu/bus_dcvs/DDR/soc:qcom,memlat:ddr:prime/cur_freq", "Prime memlat vote", ddrFrequencyValue},
	{"/sys/devices/system/cpu/bus_dcvs/DDR/soc:qcom,memlat:ddr:gold-compute/cur_freq", "Compute memlat vote", ddrFrequencyValue},
	{"/sys/kernel/dma_heap/total_pools_kb", "DMA heap pools", kibibytesValue},
	{"/sys/block/zram0/disksize", "Zram capacity", bytesValue},
	{"/sys/block/zram0/comp_algorithm", "Zram algorithm", selectedValue},
}

func newMemoryCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "memory",
		Short: "Show DDR internals and zram compression statistics",
		Args:  cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			metrics := readMemory()
			table := tabwriter.NewWriter(command.OutOrStdout(), 0, 0, 2, ' ', 0)
			for _, metric := range metrics {
				fmt.Fprintf(table, "%s:\t%s\n", metric.label, metric.value)
			}
			return table.Flush()
		},
	}
}

func readMemory() []batteryMetric {
	metrics := make([]batteryMetric, 0, len(memoryFields)+6)
	for _, field := range memoryFields {
		raw, err := readText(field.path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			metrics = append(metrics, batteryMetric{label: field.label, value: readErrorValue(err)})
			continue
		}
		value, err := field.format(raw)
		if err != nil {
			value = "invalid value: " + err.Error()
		}
		metrics = append(metrics, batteryMetric{label: field.label, value: value})
	}
	metrics = append(metrics, readZramStats()...)
	return metrics
}

func readZramStats() []batteryMetric {
	raw, err := readText("/sys/block/zram0/mm_stat")
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return []batteryMetric{{label: "Zram statistics", value: readErrorValue(err)}}
	}
	fields := strings.Fields(raw)
	if len(fields) < 3 {
		return []batteryMetric{{label: "Zram statistics", value: "invalid value"}}
	}
	original, errOriginal := strconv.ParseUint(fields[0], 10, 64)
	compressed, errCompressed := strconv.ParseUint(fields[1], 10, 64)
	physical, errPhysical := strconv.ParseUint(fields[2], 10, 64)
	if errOriginal != nil || errCompressed != nil || errPhysical != nil {
		return []batteryMetric{{label: "Zram statistics", value: "invalid value"}}
	}
	metrics := []batteryMetric{
		{label: "Zram data stored", value: formatBytes(original)},
		{label: "Zram compressed data", value: formatBytes(compressed)},
		{label: "Zram physical memory", value: formatBytes(physical)},
	}
	if compressed > 0 {
		metrics = append(metrics, batteryMetric{label: "Zram compression ratio", value: fmt.Sprintf("%.2f:1", float64(original)/float64(compressed))})
	}
	if original > physical {
		metrics = append(metrics, batteryMetric{label: "Zram memory saved", value: formatBytes(original - physical)})
	}
	return metrics
}

func totalMemoryValue(value string) (string, error) {
	for _, line := range strings.Split(value, "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[0] == "MemTotal:" {
			kib, err := strconv.ParseUint(fields[1], 10, 64)
			if err != nil {
				return "", err
			}
			return formatBytes(kib * 1024), nil
		}
	}
	return "", errors.New("MemTotal is missing")
}

func ddrFrequencyValue(value string) (string, error) {
	khz, err := strconv.ParseUint(value, 10, 64)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%.0f MHz", float64(khz)/1000), nil
}

func kibibytesValue(value string) (string, error) {
	kib, err := strconv.ParseUint(value, 10, 64)
	if err != nil {
		return "", err
	}
	return formatBytes(kib * 1024), nil
}

func bytesValue(value string) (string, error) {
	bytes, err := strconv.ParseUint(value, 10, 64)
	if err != nil {
		return "", err
	}
	return formatBytes(bytes), nil
}

func formatBytes(bytes uint64) string {
	const (
		mebibyte = 1024 * 1024
		gibibyte = 1024 * mebibyte
	)
	if bytes < gibibyte {
		return fmt.Sprintf("%.2f MiB", float64(bytes)/mebibyte)
	}
	return fmt.Sprintf("%.2f GiB", float64(bytes)/gibibyte)
}
