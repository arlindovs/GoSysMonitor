// Package ui - Módulo de interface do usuário TUI
// Package ui - TUI user interface module
package ui

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"gosysmonitor/collector"
)

// CreateUptimeBox cria o painel de exibição do uptime
// CreateUptimeBox creates the uptime display panel
func CreateUptimeBox() *tview.TextView {
	box := tview.NewTextView().
		SetDynamicColors(true).
		SetTextAlign(tview.AlignCenter)

	box.SetBorder(true).
		SetTitle(" ⏱️  UPTIME DO SISTEMA ").
		SetTitleColor(ColorTitle).
		SetBorderColor(ColorBorder)

	return box
}

// UpdateUptimeBox atualiza o conteúdo do painel de uptime
// UpdateUptimeBox updates the uptime panel content
func UpdateUptimeBox(box *tview.TextView) {
	uptime, err := collector.GetUptime()
	if err != nil {
		box.SetText(fmt.Sprintf("[red]Erro: %v[-]", err))
		return
	}

	box.SetText(fmt.Sprintf("[white]🖥️  %s[-]", uptime))
}

// CreateCPUBox cria o painel de exibição da CPU
// CreateCPUBox creates the CPU display panel
func CreateCPUBox() *tview.TextView {
	box := tview.NewTextView().
		SetDynamicColors(true).
		SetTextAlign(tview.AlignCenter)

	box.SetBorder(true).
		SetTitle(" 🔧 CPU ").
		SetTitleColor(ColorTitle).
		SetBorderColor(ColorBorder)

	return box
}

// UpdateCPUBox atualiza o conteúdo do painel de CPU
// UpdateCPUBox updates the CPU panel content
func UpdateCPUBox(box *tview.TextView) {
	usage, err := collector.GetCPUUsage()
	if err != nil {
		box.SetText(fmt.Sprintf("[red]Erro: %v[-]", err))
		return
	}

	// Obtém a cor baseada no uso
	// Gets the color based on usage
	color := getColorTag(usage)
	progressBar := GetProgressBar(usage, 20)

	box.SetText(fmt.Sprintf("\n%s%s[-]\n\n%s%.1f%%[-]", color, progressBar, color, usage))
}

// CreateMemoryBox cria o painel de exibição da memória
// CreateMemoryBox creates the memory display panel
func CreateMemoryBox() *tview.TextView {
	box := tview.NewTextView().
		SetDynamicColors(true).
		SetTextAlign(tview.AlignCenter)

	box.SetBorder(true).
		SetTitle(" 💾 MEMÓRIA RAM ").
		SetTitleColor(ColorTitle).
		SetBorderColor(ColorBorder)

	return box
}

// UpdateMemoryBox atualiza o conteúdo do painel de memória
// UpdateMemoryBox updates the memory panel content
func UpdateMemoryBox(box *tview.TextView) {
	memInfo, err := collector.GetMemoryInfo()
	if err != nil {
		box.SetText(fmt.Sprintf("[red]Erro: %v[-]", err))
		return
	}

	// Obtém a cor baseada no uso
	// Gets the color based on usage
	color := getColorTag(memInfo.UsedPercent)
	progressBar := GetProgressBar(memInfo.UsedPercent, 20)

	usedStr := collector.FormatBytes(memInfo.Used)
	totalStr := collector.FormatBytes(memInfo.Total)

	box.SetText(fmt.Sprintf("\n%s%s[-]\n\n%s%.1f%%[-] | %s / %s",
		color, progressBar, color, memInfo.UsedPercent, usedStr, totalStr))
}

// CreateDiskTable cria a tabela de uso dos discos
// CreateDiskTable creates the disk usage table
func CreateDiskTable() *tview.Table {
	table := tview.NewTable().
		SetBorders(false).
		SetSelectable(false, false)

	table.SetBorder(true).
		SetTitle(" 💿 USO DOS DISCOS ").
		SetTitleColor(ColorTitle).
		SetBorderColor(ColorBorder)

	return table
}

// UpdateDiskTable atualiza o conteúdo da tabela de discos
// UpdateDiskTable updates the disk table content
func UpdateDiskTable(table *tview.Table) {
	disks, err := collector.GetDiskUsage()
	if err != nil {
		table.Clear()
		table.SetCell(0, 0, tview.NewTableCell(fmt.Sprintf("Erro: %v", err)).SetTextColor(tcell.ColorRed))
		return
	}

	table.Clear()

	// Cabeçalhos da tabela
	// Table headers
	headers := []string{"Disco", "Tipo", "Total", "Usado", "Livre", "% Uso"}
	for col, header := range headers {
		cell := tview.NewTableCell(header).
			SetTextColor(ColorTitle).
			SetAlign(tview.AlignCenter).
			SetExpansion(1).
			SetSelectable(false)
		table.SetCell(0, col, cell)
	}

	// Dados dos discos
	// Disk data
	for row, disk := range disks {
		rowIndex := row + 1
		usageColor := GetUsageColor(disk.UsedPercent)

		// Coluna: Disco
		// Column: Disk
		table.SetCell(rowIndex, 0, tview.NewTableCell(disk.MountPoint).
			SetTextColor(ColorText).
			SetAlign(tview.AlignCenter))

		// Coluna: Tipo
		// Column: Type
		table.SetCell(rowIndex, 1, tview.NewTableCell(disk.FSType).
			SetTextColor(ColorText).
			SetAlign(tview.AlignCenter))

		// Coluna: Total
		// Column: Total
		table.SetCell(rowIndex, 2, tview.NewTableCell(collector.FormatBytes(disk.Total)).
			SetTextColor(ColorText).
			SetAlign(tview.AlignCenter))

		// Coluna: Usado
		// Column: Used
		table.SetCell(rowIndex, 3, tview.NewTableCell(collector.FormatBytes(disk.Used)).
			SetTextColor(usageColor).
			SetAlign(tview.AlignCenter))

		// Coluna: Livre
		// Column: Free
		table.SetCell(rowIndex, 4, tview.NewTableCell(collector.FormatBytes(disk.Free)).
			SetTextColor(ColorNormal).
			SetAlign(tview.AlignCenter))

		// Coluna: % Uso
		// Column: % Usage
		table.SetCell(rowIndex, 5, tview.NewTableCell(fmt.Sprintf("%.1f%%", disk.UsedPercent)).
			SetTextColor(usageColor).
			SetAlign(tview.AlignCenter))
	}
}

// getColorTag retorna a tag de cor tview baseada na porcentagem
// getColorTag returns the tview color tag based on percentage
func getColorTag(percentage float64) string {
	switch {
	case percentage >= 80:
		return "[red]"
	case percentage >= 60:
		return "[yellow]"
	default:
		return "[green]"
	}
}
