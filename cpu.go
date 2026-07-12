package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"
)

type cpuSample struct {
	idleUS uint64
}

type cpuStat struct {
	total uint64
	idle  uint64
}

type cpuResult struct {
	cpu        int
	freqKHz    uint64
	maxFreqKHz uint64
	busy       float64
}

type frequency struct {
	currentKHz uint64
	maxKHz     uint64
}

func newCPUCommand() *cobra.Command {
	interval := 500 * time.Millisecond
	command := &cobra.Command{
		Use:   "cpu",
		Short: "Show a one-shot CPU frequency and utilization snapshot",
		Args:  cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			if interval <= 0 {
				return errors.New("interval must be positive")
			}
			results, err := measureCPU("/sys/devices/system/cpu", interval)
			if err != nil {
				return err
			}
			table := tabwriter.NewWriter(command.OutOrStdout(), 0, 0, 2, ' ', 0)
			fmt.Fprintln(table, "CPU\tFREQUENCY\tMAX\tBUSY")
			for _, result := range results {
				fmt.Fprintf(table, "%d\t%.0f MHz\t%.0f MHz\t%.1f%%\n", result.cpu,
					float64(result.freqKHz)/1000, float64(result.maxFreqKHz)/1000, result.busy)
			}
			return table.Flush()
		},
	}
	command.Flags().DurationVarP(&interval, "interval", "i", interval, "measurement interval")
	return command
}

func measureCPU(root string, interval time.Duration) ([]cpuResult, error) {
	usage, err := sampleCPUUsage(root, interval)
	if err != nil {
		return nil, err
	}
	frequencies, err := readFrequencies(root)
	if err != nil {
		return nil, err
	}

	results := make([]cpuResult, 0, len(frequencies))
	for cpu, frequency := range frequencies {
		busy, ok := usage[cpu]
		if !ok {
			continue
		}
		results = append(results, cpuResult{
			cpu: cpu, freqKHz: frequency.currentKHz, maxFreqKHz: frequency.maxKHz, busy: busy,
		})
	}
	sort.Slice(results, func(i, j int) bool { return results[i].cpu < results[j].cpu })
	if len(results) == 0 {
		return nil, errors.New("no online CPUs with readable cpufreq and cpuidle data")
	}
	return results, nil
}

func sampleCPUUsage(root string, interval time.Duration) (map[int]float64, error) {
	before, err := readCPUStat("/proc/stat")
	if err == nil {
		time.Sleep(interval)
		after, err := readCPUStat("/proc/stat")
		if err != nil {
			return nil, err
		}
		usage := make(map[int]float64, len(after))
		for cpu, current := range after {
			if previous, ok := before[cpu]; ok {
				usage[cpu] = statBusyPercent(previous, current)
			}
		}
		return usage, nil
	}
	if !errors.Is(err, fs.ErrPermission) && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}

	idleBefore, err := readIdle(root)
	if err != nil {
		return nil, err
	}
	start := time.Now()
	time.Sleep(interval)
	elapsedUS := uint64(time.Since(start) / time.Microsecond)
	idleAfter, err := readIdle(root)
	if err != nil {
		return nil, err
	}
	usage := make(map[int]float64, len(idleAfter))
	for cpu, current := range idleAfter {
		if previous, ok := idleBefore[cpu]; ok {
			usage[cpu] = busyPercent(previous.idleUS, current.idleUS, elapsedUS)
		}
	}
	return usage, nil
}

func readCPUStat(path string) (map[int]cpuStat, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	stats := make(map[int]cpuStat)
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 5 || !strings.HasPrefix(fields[0], "cpu") || fields[0] == "cpu" {
			continue
		}
		cpu, err := strconv.Atoi(strings.TrimPrefix(fields[0], "cpu"))
		if err != nil {
			return nil, fmt.Errorf("parse %s CPU number: %w", path, err)
		}
		var values [8]uint64
		for index := 1; index < len(fields) && index <= len(values); index++ {
			value, err := strconv.ParseUint(fields[index], 10, 64)
			if err != nil {
				return nil, fmt.Errorf("parse %s %s: %w", path, fields[0], err)
			}
			values[index-1] = value
		}
		var total uint64
		for _, value := range values {
			total += value
		}
		stats[cpu] = cpuStat{total: total, idle: values[3] + values[4]}
	}
	if len(stats) == 0 {
		return nil, fmt.Errorf("%s contains no per-CPU counters", path)
	}
	return stats, nil
}

func statBusyPercent(before, after cpuStat) float64 {
	if after.total <= before.total || after.idle < before.idle {
		return 0
	}
	total := after.total - before.total
	idle := after.idle - before.idle
	if idle >= total {
		return 0
	}
	return 100 * (1 - float64(idle)/float64(total))
}

func readIdle(root string) (map[int]cpuSample, error) {
	cpuDirs, err := filepath.Glob(filepath.Join(root, "cpu[0-9]*"))
	if err != nil {
		return nil, err
	}
	out := make(map[int]cpuSample)
	for _, dir := range cpuDirs {
		cpu, err := strconv.Atoi(strings.TrimPrefix(filepath.Base(dir), "cpu"))
		if err != nil || !isOnline(dir) {
			continue
		}
		files, err := filepath.Glob(filepath.Join(dir, "cpuidle", "state*", "time"))
		if err != nil || len(files) == 0 {
			continue
		}
		var total uint64
		valid := true
		for _, file := range files {
			value, err := readUint(file)
			if err != nil {
				valid = false
				break
			}
			total += value
		}
		if valid {
			out[cpu] = cpuSample{idleUS: total}
		}
	}
	if len(out) == 0 {
		return nil, errors.New("no readable CPU idle counters")
	}
	return out, nil
}

func readFrequencies(root string) (map[int]frequency, error) {
	policies, err := filepath.Glob(filepath.Join(root, "cpufreq", "policy*"))
	if err != nil {
		return nil, err
	}
	out := make(map[int]frequency)
	for _, policy := range policies {
		current, err := readUint(filepath.Join(policy, "scaling_cur_freq"))
		if err != nil {
			continue
		}
		maximum, err := readUint(filepath.Join(policy, "cpuinfo_max_freq"))
		if err != nil {
			continue
		}
		cpus, err := os.ReadFile(filepath.Join(policy, "affected_cpus"))
		if err != nil {
			continue
		}
		for _, field := range strings.Fields(string(cpus)) {
			cpu, err := strconv.Atoi(field)
			if err == nil {
				out[cpu] = frequency{currentKHz: current, maxKHz: maximum}
			}
		}
	}
	if len(out) == 0 {
		return nil, errors.New("no readable cpufreq policies")
	}
	return out, nil
}

func isOnline(cpuDir string) bool {
	value, err := os.ReadFile(filepath.Join(cpuDir, "online"))
	return errors.Is(err, fs.ErrNotExist) || (err == nil && strings.TrimSpace(string(value)) == "1")
}

func busyPercent(beforeIdle, afterIdle, wallUS uint64) float64 {
	if wallUS == 0 || afterIdle < beforeIdle {
		return 0
	}
	idle := afterIdle - beforeIdle
	if idle >= wallUS {
		return 0
	}
	return 100 * (1 - float64(idle)/float64(wallUS))
}
