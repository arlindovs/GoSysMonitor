// Package collector - Módulo de coleta de métricas do sistema
// Package collector - System metrics collection module
package collector

import (
	"fmt"

	"github.com/shirou/gopsutil/v3/disk"
)

// DiskInfo contém informações sobre o uso de um disco/partição
// DiskInfo contains information about a disk/partition usage
type DiskInfo struct {
	MountPoint  string  // Ponto de montagem / Mount point
	Total       uint64  // Espaço total em bytes / Total space in bytes
	Used        uint64  // Espaço usado em bytes / Used space in bytes
	Free        uint64  // Espaço livre em bytes / Free space in bytes
	UsedPercent float64 // Porcentagem de uso / Usage percentage
	FSType      string  // Tipo de sistema de arquivos / File system type
}

// GetDiskUsage retorna informações sobre o uso de todos os discos/partições
// GetDiskUsage returns information about all disks/partitions usage
func GetDiskUsage() ([]DiskInfo, error) {
	// Obtém lista de partições
	// Gets list of partitions
	partitions, err := disk.Partitions(false)
	if err != nil {
		return nil, fmt.Errorf("erro ao obter partições: %w", err)
	}

	var disks []DiskInfo

	// Itera sobre cada partição para obter estatísticas de uso
	// Iterates over each partition to get usage statistics
	for _, partition := range partitions {
		// Ignora partições de sistema/virtuais
		// Ignores system/virtual partitions
		if partition.Fstype == "" || partition.Fstype == "squashfs" {
			continue
		}

		usage, err := disk.Usage(partition.Mountpoint)
		if err != nil {
			// Continua para a próxima partição em caso de erro
			// Continues to next partition on error
			continue
		}

		// Ignora partições com tamanho zero
		// Ignores partitions with zero size
		if usage.Total == 0 {
			continue
		}

		disks = append(disks, DiskInfo{
			MountPoint:  partition.Mountpoint,
			Total:       usage.Total,
			Used:        usage.Used,
			Free:        usage.Free,
			UsedPercent: usage.UsedPercent,
			FSType:      partition.Fstype,
		})
	}

	return disks, nil
}
