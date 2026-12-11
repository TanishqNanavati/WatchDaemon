package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	monitor "github.com/TanishqNanavati/WatchDaemon/internals/monitoring"
)

type MetricResult struct {
	Name  string
	Value any
	Err   error
}

const collectionInterval = 3 * time.Second
const collectionTimeout = 2 * time.Second

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// Read initial CPU statistics.
	prevCPU, err := monitor.ReadCPUStats()
	if err != nil {
		fmt.Println("Error reading CPU:", err)
		return
	}

	// Create a ticker.
	ticker := time.NewTicker(collectionInterval)
	defer ticker.Stop()

	fmt.Println("WatchDaemon started...")
	fmt.Println("Press Ctrl+C to stop.")

	for {
		select {
		case <-ctx.Done():
			fmt.Println("\nShutting down WatchDaemon...")
			return

		case <-ticker.C:
			fmt.Println("\n================================")
			fmt.Println("Time:", time.Now().Format(time.RFC3339))
			fmt.Println("================================")

			// Create a timeout context for this collection cycle.
			collectionCtx, cancel := context.WithTimeout(
				ctx,
				collectionTimeout,
			)

			results := make(chan MetricResult, 4)

			var wg sync.WaitGroup

			// CPU collector
			wg.Add(1)
			go func() {
				defer wg.Done()

				currCPU, err := monitor.ReadCPUStats()
				if err != nil {
					results <- MetricResult{Name: "CPU", Err: err}
					return
				}

				usage := monitor.CalculateCPUUsage(prevCPU, currCPU)
				prevCPU = currCPU

				results <- MetricResult{
					Name:  "CPU",
					Value: usage,
				}
			}()

			// RAM collector
			wg.Add(1)
			go func() {
				defer wg.Done()

				ram, err := monitor.ReadRAMStats()
				results <- MetricResult{
					Name:  "RAM",
					Value: ram,
					Err:   err,
				}
			}()

			// Disk collector
			wg.Add(1)
			go func() {
				defer wg.Done()

				disk, err := monitor.ReadDiskStats("/")
				results <- MetricResult{
					Name:  "DISK",
					Value: disk,
					Err:   err,
				}
			}()

			// Network collector
			wg.Add(1)
			go func() {
				defer wg.Done()

				network, err := monitor.ReadNetworkStats()
				results <- MetricResult{
					Name:  "NETWORK",
					Value: network,
					Err:   err,
				}
			}()

			// Wait for all collectors in the background.
			done := make(chan struct{})

			go func() {
				wg.Wait()
				close(done)
			}()

			received := 0

			for received < 4 {
				select {
				case result := <-results:
					received++
					printResult(result)

				case <-done:
					// All collectors have finished.
					for received < 4 {
						result := <-results
						received++
						printResult(result)
					}

				case <-collectionCtx.Done():
					fmt.Println("\nCollection timed out or shutdown requested.")
					goto finished
				}
			}

		finished:
			cancel()
			fmt.Println("\nCollection cycle finished.")
		}
	}
}

func printResult(result MetricResult) {
	if result.Err != nil {
		fmt.Println(result.Name, "error:", result.Err)
		return
	}

	fmt.Println("\n" + result.Name)
	fmt.Println("--------------------------------")

	switch value := result.Value.(type) {
	case float64:
		fmt.Printf("Usage: %.2f%%\n", value)

	case monitor.RAMStats:
		value.Print()

	case monitor.DiskStats:
		value.Print()

	case []monitor.NetworkStats:
		for _, n := range value {
			n.Print()
		}
	}
}
