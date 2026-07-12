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

type result struct {
	cpu        int
	freqKHz    uint64
	maxFreqKHz uint64
	busy       float64
}

type frequency struct {
	currentKHz uint64
	maxKHz     uint64
}

func main() {
	command := newRootCommand()
	if err := command.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "asystop: %v\n", err)
		os.Exit(1)
	}
}

func newRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:           "asystop",
		Short:         "Inspect Android and Linux system performance",
		Args:          cobra.NoArgs,
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	root.AddCommand(newCPUCommand())
	return root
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
			results, err := measure("/sys/devices/system/cpu", interval)
			if err != nil {
				return err
			}
			table := tabwriter.NewWriter(command.OutOrStdout(), 0, 0, 2, ' ', 0)
			fmt.Fprintln(table, "CPU\tFREQUENCY\tMAX\tBUSY")
			for _, r := range results {
				fmt.Fprintf(table, "%d\t%.0f MHz\t%.0f MHz\t%.1f%%\n",
					r.cpu, float64(r.freqKHz)/1000, float64(r.maxFreqKHz)/1000, r.busy)
			}
			return table.Flush()
		},
	}
	command.Flags().DurationVarP(&interval, "interval", "i", interval, "measurement interval")
	return command
}

func measure(root string, interval time.Duration) ([]result, error) {
	before, err := readIdle(root)
	if err != nil {
		return nil, err
	}
	start := time.Now()
	time.Sleep(interval)
	elapsedUS := uint64(time.Since(start) / time.Microsecond)
	after, err := readIdle(root)
	if err != nil {
		return nil, err
	}
	frequencies, err := readFrequencies(root)
	if err != nil {
		return nil, err
	}

	results := make([]result, 0, len(frequencies))
	for cpu, frequency := range frequencies {
		a, okA := after[cpu]
		b, okB := before[cpu]
		if !okA || !okB {
			continue
		}
		results = append(results, result{
			cpu:        cpu,
			freqKHz:    frequency.currentKHz,
			maxFreqKHz: frequency.maxKHz,
			busy:       busyPercent(b.idleUS, a.idleUS, elapsedUS),
		})
	}
	sort.Slice(results, func(i, j int) bool { return results[i].cpu < results[j].cpu })
	if len(results) == 0 {
		return nil, errors.New("no online CPUs with readable cpufreq and cpuidle data")
	}
	return results, nil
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

func readUint(path string) (uint64, error) {
	value, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	return strconv.ParseUint(strings.TrimSpace(string(value)), 10, 64)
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
