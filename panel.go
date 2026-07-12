package main

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

func newPanelCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "panel",
		Short: "Show display panel, backlight, and frame status",
		Args:  cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			metrics := readPanel()
			table := tabwriter.NewWriter(command.OutOrStdout(), 0, 0, 2, ' ', 0)
			for _, metric := range metrics {
				fmt.Fprintf(table, "%s:\t%s\n", metric.label, metric.value)
			}
			return table.Flush()
		},
	}
}

func readPanel() []batteryMetric {
	const (
		connector = "/sys/class/drm/card0-DSI-1"
		panel     = "/sys/class/drm/sde-conn-2-DSI-1"
		backlight = "/sys/class/backlight/panel0-backlight"
		crtc      = "/sys/class/drm/card0-sde-crtc-0"
	)

	var metrics []batteryMetric
	metrics = appendPanelAttribute(metrics, connector, sysfsAttribute{"status", "Status", textValue})
	metrics = appendPanelAttribute(metrics, connector, sysfsAttribute{"enabled", "Enabled", textValue})
	metrics = appendPanelAttribute(metrics, connector, sysfsAttribute{"dpms", "DPMS", textValue})
	metrics = appendPanelAttribute(metrics, connector, sysfsAttribute{"connector_id", "Connector ID", textValue})

	if value, err := readText(filepath.Join(connector, "modes")); err == nil {
		metrics = append(metrics, parsePanelModes(value)...)
	} else if !errors.Is(err, fs.ErrNotExist) {
		metrics = append(metrics, batteryMetric{label: "Modes", value: readErrorValue(err)})
	}

	metrics = appendPanelAttribute(metrics, panel, sysfsAttribute{"panel_power_state", "Panel power state", textValue})
	metrics = appendPanelAttribute(metrics, panel, sysfsAttribute{"twm_enable", "TWM enabled", booleanValue})

	brightness, brightnessErr := readText(filepath.Join(backlight, "brightness"))
	maximum, maximumErr := readText(filepath.Join(backlight, "max_brightness"))
	if brightnessErr == nil && maximumErr == nil {
		metrics = append(metrics, batteryMetric{label: "Brightness", value: formatBrightness(brightness, maximum)})
	} else {
		metrics = appendReadFailure(metrics, "Brightness", brightnessErr, maximumErr)
	}
	metrics = appendPanelAttribute(metrics, backlight, sysfsAttribute{"actual_brightness", "Actual brightness", textValue})
	metrics = appendPanelAttribute(metrics, backlight, sysfsAttribute{"bl_power", "Backlight power", textValue})
	metrics = appendPanelAttribute(metrics, backlight, sysfsAttribute{"type", "Backlight type", textValue})
	metrics = appendPanelAttribute(metrics, backlight, sysfsAttribute{"scale", "Brightness scale", textValue})
	metrics = appendPanelAttribute(metrics, crtc, sysfsAttribute{"measured_fps", "Measured FPS", measuredFPSValue})
	metrics = appendPanelAttribute(metrics, crtc, sysfsAttribute{"fps_periodicity_ms", "FPS sample period", suffixValue(" ms")})
	return metrics
}

func appendPanelAttribute(metrics []batteryMetric, root string, attribute sysfsAttribute) []batteryMetric {
	value, err := readText(filepath.Join(root, attribute.file))
	if errors.Is(err, fs.ErrNotExist) {
		return metrics
	}
	if err != nil {
		return append(metrics, batteryMetric{label: attribute.label, value: readErrorValue(err)})
	}
	formatted, err := attribute.format(value)
	if err != nil {
		formatted = "invalid value: " + err.Error()
	}
	return append(metrics, batteryMetric{label: attribute.label, value: formatted})
}

func appendReadFailure(metrics []batteryMetric, label string, failures ...error) []batteryMetric {
	for _, err := range failures {
		if err == nil || errors.Is(err, fs.ErrNotExist) {
			continue
		}
		return append(metrics, batteryMetric{label: label, value: readErrorValue(err)})
	}
	return metrics
}

func parsePanelModes(value string) []batteryMetric {
	resolutions := make(map[string]struct{})
	refreshRates := make(map[int]struct{})
	modeTypes := make(map[string]struct{})
	for _, mode := range strings.Fields(value) {
		parts := strings.SplitN(mode, "x", 3)
		if len(parts) != 3 {
			continue
		}
		resolution := parts[0] + "×" + parts[1]
		resolutions[resolution] = struct{}{}
		rest := parts[2]
		index := 0
		for index < len(rest) && rest[index] >= '0' && rest[index] <= '9' {
			index++
		}
		refresh, err := strconv.Atoi(rest[:index])
		if err == nil {
			refreshRates[refresh] = struct{}{}
		}
		if modeType := strings.TrimSpace(rest[index:]); modeType != "" {
			switch modeType {
			case "cmd":
				modeType = "command"
			case "vid":
				modeType = "video"
			}
			modeTypes[modeType] = struct{}{}
		}
	}
	var metrics []batteryMetric
	if values := sortedKeys(resolutions); len(values) > 0 {
		metrics = append(metrics, batteryMetric{label: "Resolution", value: strings.Join(values, ", ")})
	}
	if len(refreshRates) > 0 {
		values := make([]int, 0, len(refreshRates))
		for value := range refreshRates {
			values = append(values, value)
		}
		sort.Ints(values)
		text := make([]string, len(values))
		for index, value := range values {
			text[index] = strconv.Itoa(value)
		}
		metrics = append(metrics, batteryMetric{label: "Refresh rates", value: strings.Join(text, ", ") + " Hz"})
	}
	if values := sortedKeys(modeTypes); len(values) > 0 {
		metrics = append(metrics, batteryMetric{label: "Mode", value: strings.Join(values, ", ")})
	}
	return metrics
}

func sortedKeys(values map[string]struct{}) []string {
	keys := make([]string, 0, len(values))
	for value := range values {
		keys = append(keys, value)
	}
	sort.Strings(keys)
	return keys
}

func formatBrightness(value, maximum string) string {
	current, currentErr := strconv.ParseUint(value, 10, 64)
	max, maxErr := strconv.ParseUint(maximum, 10, 64)
	if currentErr != nil || maxErr != nil || max == 0 {
		return value + " / " + maximum
	}
	return fmt.Sprintf("%d / %d (%.1f%%)", current, max, 100*float64(current)/float64(max))
}

func measuredFPSValue(value string) (string, error) {
	fields := strings.Fields(value)
	for index, field := range fields {
		if field == "fps:" && index+1 < len(fields) {
			return fields[index+1], nil
		}
		if strings.HasPrefix(field, "fps:") {
			return strings.TrimPrefix(field, "fps:"), nil
		}
	}
	return value, nil
}
