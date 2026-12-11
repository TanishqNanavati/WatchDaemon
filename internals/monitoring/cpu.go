package monitor

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// User	: Time spent executing normal user-space processes
// Nice	: Time spent executing processes with adjusted scheduling priority
// System : Time spent executing kernel code
// Idle	: Time spent with the CPU idle

type CPUStats struct {
	User   uint64
	Nice   uint64
	System uint64
	Idle   uint64
}

func ReadCPUStats() (CPUStats, error) {
	file, err := os.Open("/proc/stat")

	if err != nil {
		return CPUStats{}, err
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)

	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return CPUStats{}, err
		}
		return CPUStats{}, fmt.Errorf("empty /proc/stat")
	}

	line := scanner.Text()

	fields := strings.Fields(line)

	if len(fields) < 5 || fields[0] != "cpu" {
		return CPUStats{}, fmt.Errorf("invalid CPU statistics")
	}

	user, err := strconv.ParseUint(fields[1], 10, 64)
	if err != nil {
		return CPUStats{}, err
	}

	nice, err := strconv.ParseUint(fields[2], 10, 64)
	if err != nil {
		return CPUStats{}, err
	}

	system, err := strconv.ParseUint(fields[3], 10, 64)
	if err != nil {
		return CPUStats{}, err
	}

	idle, err := strconv.ParseUint(fields[4], 10, 64)
	if err != nil {
		return CPUStats{}, err
	}

	stats := CPUStats{
		User:   user,
		Nice:   nice,
		System: system,
		Idle:   idle,
	}

	return stats, nil
}

func CalculateCPUUsage(prev, curr CPUStats) float64 {
	currTotal := curr.User + curr.System + curr.Nice + curr.Idle
	prevTotal := prev.User + prev.System + prev.Nice + prev.Idle

	idle_diff := curr.Idle - prev.Idle
	total_diff := currTotal - prevTotal

	if total_diff == 0 {
		return 0
	}

	usage := (float64(total_diff) - float64(idle_diff)) / float64(total_diff)

	return usage * 100
}

func (c *CPUStats) Print() {
	fmt.Println("User : ", c.User)
	fmt.Println("System : ", c.System)
	fmt.Println("Nice : ", c.Nice)
	fmt.Println("Idle : ", c.Idle)
}
