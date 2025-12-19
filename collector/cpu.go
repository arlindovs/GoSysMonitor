// Package collector - Módulo de coleta de métricas do sistema
// Package collector - System metrics collection module
package collector

import (
	"fmt"

	"github.com/shirou/gopsutil/v3/cpu"
)

// GetCPUUsage retorna a porcentagem de uso da CPU
// GetCPUUsage returns the CPU usage percentage
func GetCPUUsage() (float64, error) {
	// Obtém a porcentagem de uso da CPU (média de todos os cores)
	// Gets the CPU usage percentage (average of all cores)
	// O parâmetro false indica que queremos a média de todos os cores
	// The false parameter indicates we want the average of all cores
	percentages, err := cpu.Percent(0, false)
	if err != nil {
		return 0, fmt.Errorf("erro ao obter uso da CPU: %w", err)
	}

	// Retorna a média geral (primeiro elemento quando percpu=false)
	// Returns the overall average (first element when percpu=false)
	if len(percentages) > 0 {
		return percentages[0], nil
	}

	return 0, nil
}

// GetCPUUsagePerCore retorna a porcentagem de uso de cada core da CPU
// GetCPUUsagePerCore returns the usage percentage of each CPU core
func GetCPUUsagePerCore() ([]float64, error) {
	// Obtém a porcentagem de uso de cada core
	// Gets the usage percentage of each core
	percentages, err := cpu.Percent(0, true)
	if err != nil {
		return nil, fmt.Errorf("erro ao obter uso da CPU por core: %w", err)
	}

	return percentages, nil
}
