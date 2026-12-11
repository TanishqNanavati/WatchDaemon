package monitor

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type NetworkStats struct {
	Interface          string
	ReceivedBytes      uint64
	ReceivedPackets    uint64
	TransmittedBytes   uint64
	TransmittedPackets uint64
}

func ReadNetworkStats() ([]NetworkStats, error) {
	file, err := os.Open("/proc/net/dev")

	if err != nil {
		return nil, err
	}

	defer file.Close()

	var interfaces []NetworkStats

	scanner := bufio.NewScanner(file)

	for i := 0; i < 2; i++ {
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				return nil, err
			}
			return nil, fmt.Errorf("invalid /proc/net/dev")
		}
	}

	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())

		if len(fields) < 17 {
			continue
		}

		interfaceName := strings.TrimSuffix(fields[0], ":")
		receivedBytes, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid received bytes for %s: %w", interfaceName, err)
		}

		receivedPackets, err := strconv.ParseUint(fields[2], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid received packets for %s: %w", interfaceName, err)
		}

		transmittedBytes, err := strconv.ParseUint(fields[9], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid transmitted bytes for %s: %w", interfaceName, err)
		}

		transmittedPackets, err := strconv.ParseUint(fields[10], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid transmitted packets for %s: %w", interfaceName, err)
		}

		stats := NetworkStats{
			Interface:          interfaceName,
			ReceivedBytes:      receivedBytes,
			ReceivedPackets:    receivedPackets,
			TransmittedBytes:   transmittedBytes,
			TransmittedPackets: transmittedPackets,
		}

		interfaces = append(interfaces, stats)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return interfaces, nil
}

func (n *NetworkStats) Print() {
	fmt.Println("Interface:", n.Interface)
	fmt.Println("Received:")
	fmt.Println("  Bytes:", FormatBytes(n.ReceivedBytes))
	fmt.Println("  Packets:", n.ReceivedPackets)

	fmt.Println("Transmitted:")
	fmt.Println("  Bytes:", FormatBytes(n.TransmittedBytes))
	fmt.Println("  Packets:", n.TransmittedPackets)
	fmt.Println("----------------------------------------")
}
