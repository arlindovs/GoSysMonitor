// Package ui - Módulo de interface do usuário TUI
// Package ui - TUI user interface module
package ui

import (
	"github.com/gdamore/tcell/v2"
)

// Constantes de cores para diferentes níveis de uso
// Color constants for different usage levels
var (
	// ColorNormal - Verde para uso normal (< 60%)
	// ColorNormal - Green for normal usage (< 60%)
	ColorNormal = tcell.ColorGreen

	// ColorWarning - Amarelo para uso moderado (60-80%)
	// ColorWarning - Yellow for moderate usage (60-80%)
	ColorWarning = tcell.ColorYellow

	// ColorCritical - Vermelho para uso crítico (> 80%)
	// ColorCritical - Red for critical usage (> 80%)
	ColorCritical = tcell.ColorRed

	// ColorTitle - Ciano para títulos
	// ColorTitle - Cyan for titles
	ColorTitle = tcell.ColorCyan

	// ColorText - Branco para texto normal
	// ColorText - White for normal text
	ColorText = tcell.ColorWhite

	// ColorBorder - Azul para bordas
	// ColorBorder - Blue for borders
	ColorBorder = tcell.ColorBlue

	// ColorBackground - Preto para fundo
	// ColorBackground - Black for background
	ColorBackground = tcell.ColorBlack
)

// GetUsageColor retorna a cor apropriada baseada na porcentagem de uso
// GetUsageColor returns the appropriate color based on usage percentage
func GetUsageColor(percentage float64) tcell.Color {
	switch {
	case percentage >= 80:
		return ColorCritical
	case percentage >= 60:
		return ColorWarning
	default:
		return ColorNormal
	}
}

// GetProgressBar cria uma barra de progresso visual
// GetProgressBar creates a visual progress bar
func GetProgressBar(percentage float64, width int) string {
	if width <= 0 {
		width = 20
	}

	// Calcula quantos blocos preencher
	// Calculates how many blocks to fill
	filled := int(percentage / 100 * float64(width))
	if filled > width {
		filled = width
	}

	// Cria a barra de progresso
	// Creates the progress bar
	bar := ""
	for i := 0; i < width; i++ {
		if i < filled {
			bar += "█"
		} else {
			bar += "░"
		}
	}

	return bar
}
