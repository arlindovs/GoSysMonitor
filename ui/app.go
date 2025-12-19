// Package ui - Módulo de interface do usuário TUI
// Package ui - TUI user interface module
package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// App representa a aplicação TUI principal
// App represents the main TUI application
type App struct {
	application *tview.Application
	uptimeBox   *tview.TextView
	cpuBox      *tview.TextView
	memoryBox   *tview.TextView
	diskTable   *tview.Table
	grid        *tview.Grid
}

// NewApp cria e configura uma nova instância da aplicação
// NewApp creates and configures a new application instance
func NewApp() *App {
	app := &App{
		application: tview.NewApplication(),
		uptimeBox:   CreateUptimeBox(),
		cpuBox:      CreateCPUBox(),
		memoryBox:   CreateMemoryBox(),
		diskTable:   CreateDiskTable(),
	}

	// Configura o layout em grid
	// Configures the grid layout
	app.setupLayout()

	// Configura os atalhos de teclado
	// Configures keyboard shortcuts
	app.setupInputHandlers()

	return app
}

// setupLayout configura o layout em grid da aplicação
// setupLayout configures the application grid layout
func (a *App) setupLayout() {
	// Cria o grid principal com linhas e colunas
	// Creates the main grid with rows and columns
	// Linhas: [uptime pequeno] [cpu/mem médio] [discos flexível]
	// Rows: [small uptime] [medium cpu/mem] [flexible disks]
	a.grid = tview.NewGrid().
		SetRows(3, 7, 0).    // Uptime: 3 linhas, CPU/Mem: 7 linhas, Discos: restante
		SetColumns(0, 0).    // Duas colunas iguais
		SetBorders(false)

	// Adiciona os componentes ao grid
	// Adds components to the grid
	// (row, col, rowSpan, colSpan, minGridHeight, minGridWidth, focus)
	a.grid.AddItem(a.uptimeBox, 0, 0, 1, 2, 0, 0, false)  // Uptime: topo, ocupa 2 colunas
	a.grid.AddItem(a.cpuBox, 1, 0, 1, 1, 0, 0, false)     // CPU: meio esquerdo
	a.grid.AddItem(a.memoryBox, 1, 1, 1, 1, 0, 0, false)  // Memória: meio direito
	a.grid.AddItem(a.diskTable, 2, 0, 1, 2, 0, 0, false)  // Discos: inferior, ocupa 2 colunas

	// Define o grid como raiz da aplicação
	// Sets the grid as the application root
	a.application.SetRoot(a.grid, true)
}

// setupInputHandlers configura os handlers de entrada do teclado
// setupInputHandlers configures keyboard input handlers
func (a *App) setupInputHandlers() {
	a.application.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		// Sair com 'q' ou 'Q'
		// Exit with 'q' or 'Q'
		if event.Rune() == 'q' || event.Rune() == 'Q' {
			a.application.Stop()
			return nil
		}

		// Sair com Ctrl+C
		// Exit with Ctrl+C
		if event.Key() == tcell.KeyCtrlC {
			a.application.Stop()
			return nil
		}

		// Sair com Escape
		// Exit with Escape
		if event.Key() == tcell.KeyEscape {
			a.application.Stop()
			return nil
		}

		return event
	})
}

// UpdateMetrics atualiza todas as métricas na interface
// UpdateMetrics updates all metrics in the interface
func (a *App) UpdateMetrics() {
	// Atualiza cada componente
	// Updates each component
	UpdateUptimeBox(a.uptimeBox)
	UpdateCPUBox(a.cpuBox)
	UpdateMemoryBox(a.memoryBox)
	UpdateDiskTable(a.diskTable)
}

// Run inicia a aplicação TUI
// Run starts the TUI application
func (a *App) Run() error {
	return a.application.Run()
}

// Stop para a aplicação TUI
// Stop stops the TUI application
func (a *App) Stop() {
	a.application.Stop()
}

// QueueUpdateDraw enfileira uma atualização da UI na thread principal
// QueueUpdateDraw queues a UI update on the main thread
func (a *App) QueueUpdateDraw(f func()) {
	a.application.QueueUpdateDraw(f)
}
