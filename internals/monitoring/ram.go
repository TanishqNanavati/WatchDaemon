package monitor

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type RAMStats struct {
	Total     uint64
	Free      uint64
	Available uint64
	Used      uint64
	Buffers   uint64
	Cached    uint64
	Usage     float64
}

func ReadRAMStats() (RAMStats, error) {
	file, err := os.Open("/proc/meminfo")

	if err != nil {
		return RAMStats{}, err
	}

	defer file.Close()

	values := make(map[string]uint64)

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())

		if len(fields) < 2 {
			continue
		}

		key := strings.TrimSuffix(fields[0], ":")
		value, err := strconv.ParseInt(fields[1], 10, 64)

		if err != nil {
			return RAMStats{}, fmt.Errorf("invalid value for %s: %w", key, err)
		}

		values[key] = uint64(value) * 1024
	}

	if err := scanner.Err(); err != nil {
		return RAMStats{}, err
	}

	total, ok := values["MemTotal"]
	if !ok {
		return RAMStats{}, fmt.Errorf("MemTotal not found")
	}

	free, ok := values["MemFree"]
	if !ok {
		return RAMStats{}, fmt.Errorf("MemFree not found")
	}

	available, ok := values["MemAvailable"]
	if !ok {
		return RAMStats{}, fmt.Errorf("MemAvailable not found")
	}

	used := total - available

	var usage float64
	if total > 0 {
		usage = float64(used) / float64(total) * 100
	}

	return RAMStats{
		Total:     total,
		Free:      free,
		Available: available,
		Used:      used,
		Buffers:   values["Buffers"],
		Cached:    values["Cached"],
		Usage:     usage,
	}, nil
}

func (r *RAMStats) Print() {
	fmt.Println("Total:", FormatBytes(r.Total))
	fmt.Println("Used:", FormatBytes(r.Used))
	fmt.Println("Free:", FormatBytes(r.Free))
	fmt.Println("Available:", FormatBytes(r.Available))
	fmt.Println("Buffers:", FormatBytes(r.Buffers))
	fmt.Println("Cached:", FormatBytes(r.Cached))
	fmt.Printf("Usage: %.2f%%\n", r.Usage)
}
