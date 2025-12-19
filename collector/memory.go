// Package collector - Módulo de coleta de métricas do sistema
// Package collector - System metrics collection module
package collector

import (
	"fmt"

	"github.com/shirou/gopsutil/v3/mem"
)

// MemoryInfo contém informações sobre o uso de memória RAM
// MemoryInfo contains information about RAM memory usage
type MemoryInfo struct {
	Total       uint64  // Total de memória em bytes / Total memory in bytes
	Used        uint64  // Memória usada em bytes / Used memory in bytes
	Free        uint64  // Memória livre em bytes / Free memory in bytes
	UsedPercent float64 // Porcentagem de uso / Usage percentage
}

// GetMemoryInfo retorna informações sobre o uso de memória RAM
// GetMemoryInfo returns information about RAM memory usage
func GetMemoryInfo() (*MemoryInfo, error) {
	// Obtém estatísticas de memória virtual
	// Gets virtual memory statistics
	vmStat, err := mem.VirtualMemory()
	if err != nil {
		return nil, fmt.Errorf("erro ao obter informações de memória: %w", err)
	}

	return &MemoryInfo{
		Total:       vmStat.Total,
		Used:        vmStat.Used,
		Free:        vmStat.Free,
		UsedPercent: vmStat.UsedPercent,
	}, nil
}

// FormatBytes converte bytes para uma string legível (KB, MB, GB)
// FormatBytes converts bytes to a readable string (KB, MB, GB)
func FormatBytes(bytes uint64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
		TB = GB * 1024
	)

	switch {
	case bytes >= TB:
		return fmt.Sprintf("%.2f TB", float64(bytes)/TB)
	case bytes >= GB:
		return fmt.Sprintf("%.2f GB", float64(bytes)/GB)
	case bytes >= MB:
		return fmt.Sprintf("%.2f MB", float64(bytes)/MB)
	case bytes >= KB:
		return fmt.Sprintf("%.2f KB", float64(bytes)/KB)
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}
