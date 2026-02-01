# Makefile para Shazam Clone - Audio Recognition API

# Variables
APP_NAME := shazam
VERSION := 1.0.0
BUILD_DIR := ./bin
CMD_DIR := ./cmd/shazam
MUSIC_DIR ?= $(or $(SHAZAM_MUSIC_DIR),./example_music)
INDEX_FILE ?= ./index.db
PORT ?= 8080

# Go parameters
GOCMD := go
GOBUILD := $(GOCMD) build
GOTEST := $(GOCMD) test
GOGET := $(GOCMD) get
GOMOD := $(GOCMD) mod
GOCLEAN := $(GOCMD) clean

# Build flags
LDFLAGS := -ldflags "-X main.Version=$(VERSION) -X main.BuildTime=$(shell date -u +%Y-%m-%dT%H:%M:%SZ)"

# Detectar sistema operativo
ifeq ($(OS),Windows_NT)
    BINARY_EXT := .exe
    RM_CMD := del /Q
    RMDIR_CMD := rmdir /S /Q
else
    BINARY_EXT :=
    RM_CMD := rm -f
    RMDIR_CMD := rm -rf
endif

# Binarios
BINARY_LINUX := $(BUILD_DIR)/$(APP_NAME)-linux
BINARY_WINDOWS := $(BUILD_DIR)/$(APP_NAME)-windows.exe
BINARY_LOCAL := $(BUILD_DIR)/$(APP_NAME)$(BINARY_EXT)

.PHONY: all build build-all build-linux build-windows deps test test-quick test-coverage test-verbose test-unit clean run index help fmt lint vet benchmark setup-hooks

# Default target
all: deps test build

## help: Mostrar esta ayuda
help:
	@echo "Shazam Clone - Audio Recognition API"
	@echo ""
	@echo "Comandos disponibles:"
	@echo ""
	@echo "Desarrollo:"
	@echo "  make deps              - Instalar dependencias de Go"
	@echo "  make build             - Compilar para el sistema actual"
	@echo "  make build-all         - Compilar para Linux y Windows"
	@echo "  make build-linux       - Compilar para Linux"
	@echo "  make build-windows     - Compilar para Windows"
	@echo ""
	@echo "Testing (OBLIGATORIO - Cobertura mínima 80%):"
	@echo "  make test              - Ejecutar tests con verificación de cobertura"
	@echo "  make test-quick        - Ejecutar tests sin verificación de cobertura"
	@echo "  make test-coverage     - Ver cobertura detallada en navegador"
	@echo "  make test-verbose      - Tests con salida detallada"
	@echo "  make test-unit         - Solo tests unitarios (excluye integración)"
	@echo "  make benchmark         - Ejecutar benchmarks de rendimiento"
	@echo ""
	@echo "Operación:"
	@echo "  make index             - Indexar biblioteca de música"
	@echo "                           Uso: make index MUSIC_DIR=/ruta/a/musica"
	@echo "  make run               - Iniciar el servidor API"
	@echo "                           Uso: make run PORT=8080 INDEX_FILE=./index.db"
	@echo ""
	@echo "Calidad de código:"
	@echo "  make fmt               - Formatear código"
	@echo "  make lint              - Ejecutar linter"
	@echo "  make vet               - Ejecutar go vet"
	@echo ""
	@echo "Utilidades:"
	@echo "  make setup-hooks       - Instalar git hooks (pre-commit, pre-push)"
	@echo "  make clean             - Limpiar binarios y archivos temporales"
	@echo "  make help              - Mostrar esta ayuda"
	@echo ""
	@echo "Variables configurables:"
	@echo "  MUSIC_DIR          - Directorio con archivos de música (default: ./example_music)"
	@echo "  INDEX_FILE         - Ruta del archivo de índice (default: ./index.db)"
	@echo "  PORT               - Puerto del servidor (default: 8080)"
	@echo ""
	@echo "Variables de entorno:"
	@echo "  SHAZAM_MUSIC_DIR   - Directorio de música por defecto"
	@echo ""
	@echo "Ejemplos:"
	@echo "  make index                              # Usa ./example_music por defecto"
	@echo "  make index MUSIC_DIR=/home/user/Music   # Usa directorio personalizado"
	@echo "  export SHAZAM_MUSIC_DIR=/home/user/Music && make index  # Usa variable de entorno"
	@echo "  make run PORT=9000 INDEX_FILE=./my-index.db"

## deps: Instalar dependencias de Go
deps:
	@echo "📦 Descargando dependencias de Go..."
	$(GOGET) -v ./...
	$(GOMOD) tidy
	@echo "✅ Dependencias instaladas correctamente"

## build: Compilar para el sistema actual
build:
	@echo "🔨 Compilando $(APP_NAME) para el sistema actual..."
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) $(LDFLAGS) -o $(BINARY_LOCAL) $(CMD_DIR)
	@echo "✅ Binario creado: $(BINARY_LOCAL)"

## build-all: Compilar para Linux y Windows
build-all: build-linux build-windows
	@echo "✅ Compilación multi-plataforma completada"

## build-linux: Compilar para Linux
build-linux:
	@echo "🔨 Compilando para Linux (amd64)..."
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BINARY_LINUX) $(CMD_DIR)
	@echo "✅ Binario Linux creado: $(BINARY_LINUX)"

## build-windows: Compilar para Windows
build-windows:
	@echo "🔨 Compilando para Windows (amd64)..."
	@mkdir -p $(BUILD_DIR)
	GOOS=windows GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BINARY_WINDOWS) $(CMD_DIR)
	@echo "✅ Binario Windows creado: $(BINARY_WINDOWS)"

## test: Ejecutar tests con verificación de cobertura mínima (80%)
test:
	@echo "🧪 Ejecutando tests..."
	$(GOTEST) -v -race -coverprofile=coverage.out ./...
	@echo ""
	@echo "📊 Cobertura de código:"
	@$(GOCMD) tool cover -func=coverage.out | tail -n 1
	@echo ""
	@echo "🔍 Verificando cobertura mínima (80%)..."
	@coverage=$$($(GOCMD) tool cover -func=coverage.out | grep total | awk '{print $$3}' | sed 's/%//'); \
	if [ $$(echo "$$coverage < 80" | bc -l) -eq 1 ]; then \
		echo "❌ ERROR: Cobertura insuficiente ($$coverage%). Mínimo requerido: 80%"; \
		echo "   Ejecuta 'make test-coverage' para ver qué falta cubrir"; \
		exit 1; \
	else \
		echo "✅ Cobertura adecuada ($$coverage%)"; \
	fi

## test-quick: Ejecutar tests sin verificación de cobertura
test-quick:
	@echo "🧪 Ejecutando tests (modo rápido)..."
	$(GOTEST) -v ./...
	@echo "✅ Tests completados"

## test-coverage: Ejecutar tests y mostrar cobertura en el navegador
test-coverage:
	@echo "🧪 Ejecutando tests con cobertura..."
	$(GOTEST) -coverprofile=coverage.out ./...
	@echo "📊 Generando reporte HTML..."
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "✅ Reporte generado: coverage.html"
	@echo "   Abriendo en navegador..."
	@if command -v xdg-open > /dev/null; then \
		xdg-open coverage.html; \
	elif command -v open > /dev/null; then \
		open coverage.html; \
	else \
		echo "   Abre manualmente: coverage.html"; \
	fi

## test-verbose: Ejecutar tests con salida detallada
test-verbose:
	@echo "🧪 Ejecutando tests (verbose)..."
	$(GOTEST) -v -race -coverprofile=coverage.out -covermode=atomic ./...
	@echo ""
	@echo "📊 Desglose de cobertura por paquete:"
	@$(GOCMD) tool cover -func=coverage.out

## test-unit: Ejecutar solo tests unitarios (excluye integración)
test-unit:
	@echo "🧪 Ejecutando tests unitarios..."
	$(GOTEST) -v -short -coverprofile=coverage.out ./...
	@echo "✅ Tests unitarios completados"

## index: Indexar biblioteca de música
## SHAZAM_MUSIC_DIR=/mnt/c/Users/jnn_z/Desktop/Proyectos/Shazam/.music_db/ make index
index: build
	@echo "🎵 Indexando biblioteca de música..."
	@if [ ! -d "$(MUSIC_DIR)" ]; then \
		echo "❌ Error: El directorio $(MUSIC_DIR) no existe"; \
		echo "   Usa: make index MUSIC_DIR=/ruta/a/tu/musica"; \
		exit 1; \
	fi
	$(BINARY_LOCAL) index --dir $(MUSIC_DIR) --output $(INDEX_FILE)
	@echo "✅ Índice creado: $(INDEX_FILE)"

## run: Iniciar el servidor API
run: build
	@echo "🚀 Iniciando servidor en puerto $(PORT)..."
	@if [ ! -f "$(INDEX_FILE)" ]; then \
		echo "⚠️  Advertencia: El índice $(INDEX_FILE) no existe"; \
		echo "   Ejecuta primero: make index MUSIC_DIR=/ruta/a/musica"; \
		echo ""; \
	fi
	$(BINARY_LOCAL) serve --index $(INDEX_FILE) --port $(PORT)

## dev: Ejecutar en modo desarrollo (con recarga automática)
dev:
	@echo "🔧 Modo desarrollo (requiere 'air' instalado)..."
	@command -v air >/dev/null 2>&1 || { \
		echo "❌ 'air' no está instalado. Instalando..."; \
		go install github.com/air-verse/air@latest; \
	}
	air

## clean: Limpiar binarios y archivos temporales
clean:
	@echo "🧹 Limpiando archivos..."
	$(RMDIR_CMD) $(BUILD_DIR)
	$(RM_CMD) coverage.out
	$(GOCLEAN)
	@echo "✅ Limpieza completada"

## install: Instalar el binario en $GOPATH/bin
install:
	@echo "📥 Instalando $(APP_NAME)..."
	$(GOCMD) install $(LDFLAGS) $(CMD_DIR)
	@echo "✅ $(APP_NAME) instalado en $(GOPATH)/bin"

## fmt: Formatear código
fmt:
	@echo "✨ Formateando código..."
	$(GOCMD) fmt ./...
	@echo "✅ Código formateado"

## lint: Ejecutar linter (requiere golangci-lint)
lint:
	@echo "🔍 Ejecutando linter..."
	@command -v golangci-lint >/dev/null 2>&1 || { \
		echo "❌ 'golangci-lint' no está instalado"; \
		echo "   Instalación: https://golangci-lint.run/usage/install/"; \
		exit 1; \
	}
	golangci-lint run ./...
	@echo "✅ Linter completado"

## vet: Ejecutar go vet
vet:
	@echo "🔍 Ejecutando go vet..."
	$(GOCMD) vet ./...
	@echo "✅ Go vet completado"

## benchmark: Ejecutar benchmarks
benchmark:
	@echo "⚡ Ejecutando benchmarks..."
	$(GOTEST) -bench=. -benchmem ./...

## docker-build: Construir imagen Docker
docker-build:
	@echo "🐳 Construyendo imagen Docker..."
	docker build -t $(APP_NAME):$(VERSION) .
	docker tag $(APP_NAME):$(VERSION) $(APP_NAME):latest
	@echo "✅ Imagen Docker creada: $(APP_NAME):$(VERSION)"

## docker-run: Ejecutar contenedor Docker
docker-run:
	@echo "🐳 Ejecutando contenedor Docker..."
	docker run -p $(PORT):$(PORT) \
		-v $(MUSIC_DIR):/music:ro \
		-v $(PWD)/index.db:/app/index.db \
		$(APP_NAME):latest

## version: Mostrar versión
version:
	@echo "$(APP_NAME) version $(VERSION)"

## setup-hooks: Instalar git hooks para verificación de tests
setup-hooks:
	@echo "🪝 Instalando git hooks..."
	@echo '#!/bin/bash' > .git/hooks/pre-commit
	@echo 'echo "🧪 Ejecutando tests antes del commit..."' >> .git/hooks/pre-commit
	@echo 'make test-quick' >> .git/hooks/pre-commit
	@echo 'if [ $$? -ne 0 ]; then' >> .git/hooks/pre-commit
	@echo '    echo "❌ Los tests fallaron. Commit cancelado."' >> .git/hooks/pre-commit
	@echo '    exit 1' >> .git/hooks/pre-commit
	@echo 'fi' >> .git/hooks/pre-commit
	@echo 'echo "✅ Tests pasaron. Continuando..."' >> .git/hooks/pre-commit
	@chmod +x .git/hooks/pre-commit
	@echo ""
	@echo '#!/bin/bash' > .git/hooks/pre-push
	@echo 'echo "🔍 Verificando cobertura antes del push..."' >> .git/hooks/pre-push
	@echo 'make test' >> .git/hooks/pre-push
	@echo 'if [ $$? -ne 0 ]; then' >> .git/hooks/pre-push
	@echo '    echo "❌ Cobertura insuficiente. Push cancelado."' >> .git/hooks/pre-push
	@echo '    exit 1' >> .git/hooks/pre-push
	@echo 'fi' >> .git/hooks/pre-push
	@echo 'echo "✅ Cobertura OK. Continuando..."' >> .git/hooks/pre-push
	@chmod +x .git/hooks/pre-push
	@echo "✅ Git hooks instalados correctamente"
	@echo "   - pre-commit: verifica que los tests pasen"
	@echo "   - pre-push: verifica cobertura mínima 80%"
