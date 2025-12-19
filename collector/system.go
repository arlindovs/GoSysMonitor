// Package collector - Módulo de coleta de métricas do sistema
// Package collector - System metrics collection module
package collector

import (
	"fmt"
	"time"

	"github.com/shirou/gopsutil/v3/host"
)

// GetUptime retorna o tempo de atividade do sistema formatado
// GetUptime returns the formatted system uptime
func GetUptime() (string, error) {
	// Obtém o tempo de boot do sistema
	// Gets the system boot time
	uptime, err := host.Uptime()
	if err != nil {
		return "", fmt.Errorf("erro ao obter uptime: %w", err)
	}

	// Converte segundos para duração legível
	// Converts seconds to readable duration
	duration := time.Duration(uptime) * time.Second
	days := int(duration.Hours()) / 24
	hours := int(duration.Hours()) % 24
	minutes := int(duration.Minutes()) % 60
	seconds := int(duration.Seconds()) % 60

	// Formata a string de saída
	// Formats the output string
	if days > 0 {
		return fmt.Sprintf("%d dias, %d horas, %d minutos, %d segundos", days, hours, minutes, seconds), nil
	}
	if hours > 0 {
		return fmt.Sprintf("%d horas, %d minutos, %d segundos", hours, minutes, seconds), nil
	}
	if minutes > 0 {
		return fmt.Sprintf("%d minutos, %d segundos", minutes, seconds), nil
	}
	return fmt.Sprintf("%d segundos", seconds), nil
}
