# GoSysMonitor 🖥️

Monitor de sistema em terminal (TUI) desenvolvido em Go. Exibe métricas do sistema em tempo real com uma interface interativa e colorida.

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go&logoColor=white)
![Platform](https://img.shields.io/badge/Platform-Windows%20%7C%20Linux%20%7C%20macOS-lightgrey)

## ✨ Funcionalidades

- ⏱️ **Uptime do Sistema** - Tempo desde o último boot
- 🔧 **Uso de CPU** - Porcentagem de utilização em tempo real
- 💾 **Memória RAM** - Uso atual e total disponível
- 💿 **Discos** - Lista de partições com espaço usado/livre
- 🎨 **Cores Dinâmicas** - Indicadores visuais para níveis críticos (>80%)

## 📋 Pré-requisitos

- **Go 1.21** ou superior

## 🚀 Instalação e Execução

### Clonar e Executar

```bash
# Clonar o repositório
git clone <url-do-repositorio>
cd GoSysMonitor

# Baixar dependências
go mod tidy

# Executar diretamente
go run .

# Ou compilar e executar
go build -o gosysmonitor.exe .
./gosysmonitor.exe
```

### Compilar para Produção

```bash
# Windows
go build -ldflags="-s -w" -o gosysmonitor.exe .

# Linux/macOS
go build -ldflags="-s -w" -o gosysmonitor .
```

## ⌨️ Controles

| Tecla | Ação |
|-------|------|
| `q` ou `Q` | Sair da aplicação |
| `Escape` | Sair da aplicação |
| `Ctrl+C` | Sair da aplicação |

## 🗂️ Estrutura do Projeto

```
GoSysMonitor/
├── go.mod              # Definição do módulo e dependências
├── go.sum              # Checksums das dependências
├── main.go             # Ponto de entrada da aplicação
├── README.md           # Este arquivo
├── collector/          # Módulo de coleta de métricas
│   ├── system.go       # Uptime do sistema
│   ├── cpu.go          # Métricas de CPU
│   ├── memory.go       # Métricas de memória RAM
│   └── disk.go         # Métricas de disco
└── ui/                 # Módulo de interface TUI
    ├── theme.go        # Cores e estilos
    ├── components.go   # Componentes visuais
    └── app.go          # Lógica principal da aplicação
```

## 🎨 Layout da Interface

```
┌─────────────────────────────────────────────────────┐
│                ⏱️  UPTIME DO SISTEMA                │
│            🖥️ 5 dias, 3 horas, 45 minutos           │
├─────────────────────────┬───────────────────────────┤
│       🔧 CPU            │      💾 MEMÓRIA RAM       │
│    ███████░░░ 65%       │    ████████░░ 78%         │
│                         │    12.5 GB / 16 GB        │
├─────────────────────────┴───────────────────────────┤
│                  💿 USO DOS DISCOS                  │
│  Disco   Tipo    Total     Usado     Livre    %Uso  │
│  C:\     NTFS    500 GB    350 GB    150 GB   70%   │
│  D:\     NTFS    1 TB      800 GB    200 GB   80%   │
└─────────────────────────────────────────────────────┘
```

## 🔧 Dependências

| Pacote | Descrição |
|--------|-----------|
| [tview](https://github.com/rivo/tview) | Framework TUI para Go |
| [tcell](https://github.com/gdamore/tcell) | Biblioteca de terminal |
| [gopsutil](https://github.com/shirou/gopsutil) | Coleta de métricas do sistema |

## 📝 Licença

Este projeto está sob a licença MIT. Veja o arquivo [LICENSE](LICENSE) para mais detalhes.

---

Desenvolvido com ❤️ em Go
