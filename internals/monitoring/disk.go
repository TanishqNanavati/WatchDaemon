package monitor

import (
	"fmt"
	"syscall"
)

type DiskStats struct {
	Path      string
	Total     uint64
	Used      uint64
	Free      uint64
	Available uint64
	Usage     float64
}

func ReadDiskStats(path string) (DiskStats, error) {
	var stat syscall.Statfs_t

	err := syscall.Statfs(path, &stat)

	if err != nil {
		return DiskStats{}, err
	}

	total := stat.Blocks * uint64(stat.Bsize)
	free := stat.Bfree * uint64(stat.Bsize)
	available := stat.Bavail * uint64(stat.Bsize)

	used := total - free

	var usage float64

	if total > 0 {
		usage = (float64(used) / float64(total)) * 100
	}

	return DiskStats{
		Path:      path,
		Total:     total,
		Used:      used,
		Free:      free,
		Available: available,
		Usage:     usage,
	}, nil
}

func FormatBytes(bytes uint64) string {
	const unit = 1024

	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}

	div := uint64(unit)
	exp := 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}

	return fmt.Sprintf("%.2f %ciB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

func (d *DiskStats) Print() {
	fmt.Println("Path : ", d.Path)
	fmt.Println("Total : ", d.Total)
	fmt.Println("Used : ", d.Used)
	fmt.Println("Free : ", d.Free)
	fmt.Println("Available : ", d.Available)
	fmt.Println("Usage : ", d.Usage, " %")
}
