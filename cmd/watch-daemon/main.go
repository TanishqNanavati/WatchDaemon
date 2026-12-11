package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	monitor "github.com/TanishqNanavati/WatchDaemon/internals/monitoring"
)

const collectionInterval = 1 * time.Second

func main() {

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)

	defer stop()

	// first reading as baseline for initial CPU statistics
	prevCPU, err := monitor.ReadCPUStats()

	if err != nil {
		fmt.Println("Error reading initial CPU stats:", err)
		return
	}

	ticker := time.NewTicker(collectionInterval)

	defer ticker.Stop()

	fmt.Println("WatchDaemon started...")
	fmt.Println("Press Ctrl+C to stop monitoring.")

	for {
		select {
		case <-ctx.Done():
			fmt.Println("\nShutdown signal received.")
			fmt.Println("WatchDaemon stopped.")
			return
		case <-ticker.C:
			fmt.Println("\n========================================")
			fmt.Println("Timestamp:", time.Now().Format(time.RFC3339))
			fmt.Println("========================================")

			currCPU, err := monitor.ReadCPUStats()
			if err != nil {
				fmt.Println("Error reading CPU:", err)
			} else {
				usage := monitor.CalculateCPUUsage(prevCPU, currCPU)
				prevCPU = currCPU

				fmt.Println("\nCPU")
				fmt.Println("----------------------------------------")
				fmt.Printf("Usage: %.2f%%\n", usage)
			}

			// Disk monitoring
			disk, err := monitor.ReadDiskStats("/")
			if err != nil {
				fmt.Println("Error reading disk:", err)
			} else {
				fmt.Println("\nDISK")
				disk.Print()
			}

			// RAM monitoring
			ram, err := monitor.ReadRAMStats()
			if err != nil {
				fmt.Println("Error reading RAM:", err)
			} else {
				fmt.Println("\nRAM")
				ram.Print()
			}

			// Network monitoring
			networkStats, err := monitor.ReadNetworkStats()
			if err != nil {
				fmt.Println("Error reading network:", err)
			} else {
				fmt.Println("\nNETWORK")

				for _, n := range networkStats {
					n.Print()
				}
			}
		}

	}

}
