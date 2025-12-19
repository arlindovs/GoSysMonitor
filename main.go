// GoSysMonitor - Monitor de Sistema em Terminal (TUI)
// GoSysMonitor - Terminal System Monitor (TUI)
//
// Uma aplicação de monitoramento de sistema em tempo real usando
// tview para a interface e gopsutil para coleta de métricas.
//
// A real-time system monitoring application using tview for the
// interface and gopsutil for metrics collection.
//
// Pressione 'q', 'Q', Escape ou Ctrl+C para sair.
// Press 'q', 'Q', Escape or Ctrl+C to exit.
package main

import (
	"fmt"
	"os"
	"time"

	"gosysmonitor/ui"
)

func main() {
	// Cria a aplicação TUI
	// Creates the TUI application
	app := ui.NewApp()

	// Canal para sinalizar término da goroutine de atualização
	// Channel to signal termination of the update goroutine
	done := make(chan bool)

	// Goroutine para atualizar métricas a cada 1 segundo
	// Goroutine to update metrics every 1 second
	go func() {
		// Cria um ticker que dispara a cada 1 segundo
		// Creates a ticker that fires every 1 second
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()

		// Atualiza imediatamente na primeira execução
		// Updates immediately on first run
		app.QueueUpdateDraw(func() {
			app.UpdateMetrics()
		})

		for {
			select {
			case <-done:
				// Sinal de término recebido
				// Termination signal received
				return
			case <-ticker.C:
				// Atualiza a interface na thread principal
				// Updates the interface on the main thread
				app.QueueUpdateDraw(func() {
					app.UpdateMetrics()
				})
			}
		}
	}()

	// Inicia a aplicação TUI (bloqueia até o usuário sair)
	// Starts the TUI application (blocks until user exits)
	if err := app.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao executar aplicação: %v\n", err)
		close(done)
		os.Exit(1)
	}

	// Sinaliza para a goroutine de atualização terminar
	// Signals the update goroutine to terminate
	close(done)
}
