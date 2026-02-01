# Shazam Clone - Audio Recognition API

[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat&logo=go)](https://golang.org)
[![Status](https://img.shields.io/badge/Status-Production%20Ready-success)](https://github.com)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

API REST en Go para identificación de canciones mediante análisis de audio fingerprinting, similar a Shazam.

> **✅ Estado del Proyecto**: Completamente implementado y funcional. Incluye todos los componentes (decoder, fingerprinting, matching, API, CLI) con tests unitarios y listo para uso en producción.

## Descripción

Este proyecto implementa un sistema de reconocimiento de audio que permite identificar canciones a partir de fragmentos cortos (5-10 segundos). La aplicación:

- Procesa una biblioteca de música local para crear una base de datos en memoria con "huellas digitales" de audio
- Indexación paralela con múltiples workers para aprovechar CPUs multi-core
- Expone una API REST con un endpoint que recibe fragmentos de audio
- Identifica canciones mediante coincidencia de patrones acústicos con scoring robusto multi-factor
- Funciona completamente offline (sin conexión a servicios externos)
- Persistencia del índice en disco con checkpoints para recuperación ante fallos
- Graceful shutdown y panic recovery para máxima estabilidad

## Cómo Funciona

### Estrategia de Audio Fingerprinting

El sistema utiliza un algoritmo inspirado en el paper original de Shazam que consta de las siguientes etapas:

#### 1. **Análisis Espectral (FFT - Fast Fourier Transform)**
- Convierte la señal de audio del dominio temporal al dominio de frecuencias
- Divide el audio en ventanas pequeñas (ej: 0.1 segundos)
- Genera un espectrograma que muestra la intensidad de cada frecuencia en el tiempo

#### 2. **Extracción de Peaks**
- Identifica los puntos de máxima energía en el espectrograma
- Filtra ruido de fondo quedándose solo con las frecuencias más prominentes
- Cada peak representa una característica distintiva de la canción
- Formato: `(tiempo, frecuencia, amplitud)`

#### 3. **Generación de Hashes Combinatorios**
- Combina pares de peaks cercanos en el tiempo para crear "constellation map"
- Cada par genera un hash único: `hash = H(freq1, freq2, delta_tiempo)`
- Almacena el offset temporal de cada hash dentro de la canción
- Estructura: `{hash: [(song_id, offset_tiempo), ...]}`

#### 4. **Indexación en Memoria**
- Construye un mapa invertido: hash → lista de (canción, posición)
- Permite búsqueda O(1) por hash
- El índice completo se guarda en disco para carga rápida

#### 5. **Matching de Fragmentos**
Cuando llega un fragmento desconocido:
1. Se generan los hashes del fragmento (mismo proceso)
2. Se buscan coincidencias de hashes en el índice
3. Se calculan offsets relativos para cada canción candidata
4. Se agrupan coincidencias por canción y alineación temporal (bins de 0.2s)
5. La canción con más coincidencias alineadas es la ganadora
6. Se calcula un score de confianza robusto (ver sección siguiente)

#### 6. **Algoritmo de Scoring Robusto**
Para reducir falsos positivos, el sistema usa un scoring multi-factor:

| Factor | Peso | Descripción |
|--------|------|-------------|
| `alignmentRatio` | 45% | % de matches alineados vs dispersos (penaliza colisiones aleatorias) |
| `matchCountFactor` | 30% | Bonus logarítmico por cantidad absoluta de matches |
| `densityFactor` | 25% | Matches por segundo de audio consultado |

**Fórmula:**
```
rawScore = 0.45 * alignmentRatio + 0.30 * matchCountFactor + 0.25 * densityFactor
confidence = sigmoid(rawScore, inflection=0.35, slope=12)
```

**Por qué funciona:**
- **alignmentRatio**: Si una canción tiene 100 matches pero solo 10 alineados en el mismo offset temporal, el ratio es 0.1, lo que penaliza fuertemente (indica colisiones aleatorias)
- **Bins de 0.2s**: Reduce la probabilidad de que matches aleatorios caigan en el mismo bin por casualidad
- **Umbrales estrictos**: Se requieren al menos 20 matches alineados con confianza >= 40%

### Ventajas de Este Enfoque

- **Robustez**: Resistente a ruido, distorsión, compresión
- **Eficiencia**: Búsqueda muy rápida incluso con miles de canciones
- **Invariante**: Funciona independiente de volumen, ecualización, etc.
- **Precisión**: Identifica canciones con fragmentos de 5-10 segundos

## Requisitos

- Go 1.21 o superior
- Bibliotecas de procesamiento de audio:
  - FFmpeg (para decodificación de formatos: MP3, WAV, FLAC, OGG, M4A)
  - PortAudio (opcional, para captura de audio en tiempo real)

### Instalación de Dependencias

**Linux (Ubuntu/Debian)**:
```bash
sudo apt-get update
sudo apt-get install ffmpeg libavcodec-dev libavformat-dev libavutil-dev
```

**Windows**:
- Descargar FFmpeg desde https://ffmpeg.org/download.html
- Agregar el binario a la variable PATH del sistema

**macOS**:
```bash
brew install ffmpeg
```

## Instalación

```bash
# Clonar el repositorio
git clone <repository-url>
cd Shazam

# Descargar dependencias de Go
make deps

# Compilar
make build

# (Opcional) Instalar git hooks para verificación automática de tests
make setup-hooks
```

## Canciones de Ejemplo

El proyecto incluye una carpeta `example_music/` con 4 canciones en formato FLAC (~119MB total):

1. **Daft Punk** - Robot Rock, Oh Yeah (45MB)
2. **Its a Golden Show** (15MB)
3. **M.O.O.N** - Hydrogen (31MB)
4. **British Sea Power** - Whirling-In-Rags, 8PM (Disco Elysium OST) (30MB)

Estas canciones se utilizan para:
- Probar el indexador con archivos reales
- Validar la extracción de fingerprints
- Testing de matching con fragmentos conocidos
- Benchmarks de rendimiento

### Uso Rápido

```bash
# Indexar las canciones de ejemplo
make index

# Esto creará el archivo index.db con las 4 canciones procesadas
```

### Crear Fragmentos de Audio para Testing

Para probar el matching, puedes crear fragmentos cortos de estas canciones usando FFmpeg:

```bash
# Crear un fragmento de 10 segundos desde el segundo 30
ffmpeg -i "example_music/02 - M.O.O.N - Hydrogen.flac" \
  -ss 00:00:30 -t 00:00:10 \
  -acodec copy \
  test/fixtures/hydrogen_fragment_30s.flac

# Convertir a MP3 (con compresión) para probar robustez
ffmpeg -i "test/fixtures/hydrogen_fragment_30s.flac" \
  -b:a 128k \
  test/fixtures/hydrogen_fragment_30s.mp3

# Agregar ruido para test más desafiante
ffmpeg -i "test/fixtures/hydrogen_fragment_30s.flac" \
  -af "volume=0.8,highpass=f=200,lowpass=f=3000" \
  test/fixtures/hydrogen_fragment_noisy.wav
```

Estos fragmentos se usarán en los tests de integración para validar que el sistema identifica correctamente las canciones.

## Inicio Rápido (Quick Start)

```bash
# 1. Instalar dependencias
make deps

# 2. (Opcional) Instalar git hooks para verificar tests automáticamente
make setup-hooks

# 3. Compilar el proyecto
make build

# 4. Indexar las canciones de ejemplo (4 canciones FLAC incluidas)
make index

# 5. Iniciar el servidor
make run

# 6. En otra terminal, probar el endpoint (cuando esté implementado)
curl -X POST http://localhost:8080/api/v1/identify \
  -F "audio=@mi_fragmento.mp3"
```

## Uso

### Comandos del Makefile

```bash
# Instalar dependencias de Go
make deps

# Compilar la aplicación
make build

# Compilar para Linux y Windows
make build-all

# Ejecutar tests
make test

# Indexar biblioteca de música (crear base de datos)
make index MUSIC_DIR=/path/to/music

# Iniciar el servidor API
make run

# Limpiar binarios
make clean

# Ayuda
make help
```

### Flujo de Trabajo Típico

#### 1. Indexar tu biblioteca de música

```bash
# Primera vez o cuando agregues nuevas canciones
./shazam index --dir /ruta/a/tu/musica --output ./index.db

# Opciones avanzadas de indexación:
./shazam index --dir /ruta/a/tu/musica \
  --output ./index.db \
  --workers 4 \           # Número de workers paralelos (0 = auto)
  --save-interval 100     # Guardar checkpoint cada N canciones

# O usando make
make index MUSIC_DIR=/ruta/a/tu/musica
```

Esto procesará todos los archivos de audio en el directorio y generará el archivo `index.db` con las huellas digitales.

**Nota**: Solo se procesan los primeros 45 segundos de cada canción, lo cual es suficiente para generar un fingerprint único y reduce significativamente el tiempo de indexación y uso de memoria.

#### 2. Iniciar el servidor

```bash
# Iniciar API en puerto 8080 (default)
./shazam serve --index ./index.db --port 8080

# O usando make
make run
```

**Nota**: El servidor soporta graceful shutdown. Al recibir `Ctrl+C` (SIGINT) o SIGTERM, esperará hasta 30 segundos para completar las requests en curso antes de terminar.

#### 3. Identificar una canción

```bash
# Usando curl
curl -X POST http://localhost:8080/api/v1/identify \
  -F "audio=@fragmento.mp3" \
  -H "Content-Type: multipart/form-data"
```

**Respuesta Exitosa**:
```json
{
  "success": true,
  "match": {
    "song_title": "Bohemian Rhapsody",
    "artist": "Queen",
    "file_path": "/music/Queen/Bohemian Rhapsody.mp3",
    "confidence_score": 0.95,
    "match_offset_seconds": 42.3
  },
  "processing_time_ms": 145
}
```

**Sin Coincidencia**:
```json
{
  "success": false,
  "error": "No match found",
  "processing_time_ms": 120
}
```

## Estructura del Proyecto

```
Shazam/
├── cmd/
│   └── shazam/
│       └── main.go              # Punto de entrada
├── internal/
│   ├── api/
│   │   ├── handler.go           # Handlers HTTP
│   │   ├── handler_test.go      # Tests de handlers
│   │   ├── router.go            # Configuración de rutas
│   │   └── router_test.go       # Tests de routing
│   ├── fingerprint/
│   │   ├── extractor.go         # Extracción de fingerprints
│   │   ├── extractor_test.go    # Tests de extracción
│   │   ├── fft.go               # Transformada de Fourier
│   │   ├── fft_test.go          # Tests de FFT
│   │   ├── peaks.go             # Detección de peaks
│   │   └── peaks_test.go        # Tests de peaks
│   ├── matcher/
│   │   ├── matcher.go           # Algoritmo de matching
│   │   ├── matcher_test.go      # Tests de matching
│   │   ├── scorer.go            # Cálculo de scores
│   │   └── scorer_test.go       # Tests de scoring
│   ├── indexer/
│   │   ├── builder.go           # Construcción del índice
│   │   ├── builder_test.go      # Tests de builder
│   │   ├── loader.go            # Carga/guardado persistente
│   │   └── loader_test.go       # Tests de loader
│   ├── audio/
│   │   ├── decoder.go           # Decodificación multi-formato
│   │   ├── decoder_test.go      # Tests de decodificación
│   │   ├── metadata.go          # Extracción de metadata
│   │   └── metadata_test.go     # Tests de metadata
│   └── database/
│       ├── memory.go            # Base de datos en memoria
│       ├── memory_test.go       # Tests de BD en memoria
│       ├── persistence.go       # Serialización a disco
│       └── persistence_test.go  # Tests de persistencia
├── pkg/
│   └── utils/                   # Utilidades compartidas
│       └── utils_test.go        # Tests de utilidades
├── test/
│   └── fixtures/                # Archivos de audio de prueba
├── Makefile                     # Comandos de compilación y uso
├── go.mod
├── go.sum
└── README.md
```

## Tests Unitarios (OBLIGATORIO)

### Política de Testing

**Este proyecto requiere tests unitarios para todo el código de producción.** No se aceptará código sin tests.

### Requisitos Mínimos

- **Cobertura mínima**: 80% del código debe estar cubierto por tests
- **Cada archivo `.go`** debe tener su correspondiente archivo `_test.go`
- **Componentes críticos** (fingerprinting, matching, indexing) deben tener cobertura >90%
- Los tests deben ser **determinísticos** (sin comportamiento aleatorio)
- Usar **table-driven tests** cuando sea apropiado

### Estructura de Tests

Cada paquete debe incluir:

1. **Tests unitarios** (`_test.go`): Pruebas de funciones individuales
2. **Tests de integración** (opcional): Pruebas de componentes completos
3. **Benchmarks** (`_bench_test.go`): Pruebas de rendimiento para código crítico
4. **Test fixtures**: Datos de prueba (archivos de audio pequeños en `test/fixtures/`)

### Convenciones de Naming

```go
// Test de función normal
func TestExtractFingerprint(t *testing.T) { ... }

// Test de tabla (múltiples casos)
func TestFFT_MultipleCases(t *testing.T) {
    tests := []struct {
        name     string
        input    []float64
        expected []complex128
    }{
        {"empty input", []float64{}, []complex128{}},
        {"single value", []float64{1.0}, []complex128{1.0}},
        // ...
    }
    // ...
}

// Benchmark
func BenchmarkExtractFingerprint(b *testing.B) { ... }

// Test de ejemplo (documentación ejecutable)
func ExampleExtractFingerprint() { ... }
```

### Comandos de Testing

```bash
# Ejecutar todos los tests
make test

# Ver cobertura de código
make test-coverage

# Ejecutar tests de un paquete específico
go test ./internal/fingerprint/...

# Ejecutar un test específico
go test -run TestExtractFingerprint ./internal/fingerprint/

# Ejecutar tests con verbose
go test -v ./...

# Ejecutar benchmarks
make benchmark

# Verificar cobertura mínima (80%)
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out | grep total | awk '{if ($3+0 < 80) exit 1}'
```

### Casos de Prueba Obligatorios

Cada componente debe probar:

1. **Casos normales**: Entradas válidas y esperadas
2. **Casos límite**: Valores vacíos, nulos, máximos/mínimos
3. **Casos de error**: Entradas inválidas, archivos corruptos
4. **Concurrencia**: Si el código usa goroutines

### Fixtures de Audio de Prueba

El directorio `test/fixtures/` debe contener:

```
test/fixtures/
├── sample_5sec.mp3          # Fragmento de 5 segundos
├── sample_10sec.wav         # Fragmento de 10 segundos
├── sample_noise.mp3         # Audio con ruido
├── sample_silence.wav       # Silencio total
├── sample_corrupt.mp3       # Archivo corrupto (para tests de error)
└── sample_different.flac    # Canción diferente para tests negativos
```

### Herramientas Recomendadas

- **testify/assert**: Aserciones más legibles
  ```go
  assert.Equal(t, expected, actual, "Los valores deben ser iguales")
  ```

- **testify/mock**: Mocks para interfaces
  ```go
  mockDB := new(MockDatabase)
  mockDB.On("Find", hash).Return(results, nil)
  ```

- **httptest**: Tests de handlers HTTP
  ```go
  req := httptest.NewRequest("POST", "/api/v1/identify", body)
  rr := httptest.NewRecorder()
  handler.ServeHTTP(rr, req)
  ```

### Integración Continua

Los tests se ejecutan automáticamente en:

- **Pre-commit hook**: Antes de cada commit (local)
- **Pre-push hook**: Antes de cada push (local)
- **CI/CD pipeline**: En cada push/PR (GitHub Actions)
- **Pre-release**: Antes de generar builds

### Configurar Git Hooks (Recomendado)

Para asegurar que nunca se commitee código sin tests, configura estos hooks:

**Pre-commit hook** (`.git/hooks/pre-commit`):
```bash
#!/bin/bash
echo "🧪 Ejecutando tests antes del commit..."

# Ejecutar tests
make test-quick

if [ $? -ne 0 ]; then
    echo "❌ Los tests fallaron. Commit cancelado."
    echo "   Arregla los tests antes de commitear."
    exit 1
fi

echo "✅ Tests pasaron. Continuando con el commit..."
exit 0
```

**Pre-push hook** (`.git/hooks/pre-push`):
```bash
#!/bin/bash
echo "🔍 Verificando cobertura de tests antes del push..."

# Ejecutar tests con verificación de cobertura
make test

if [ $? -ne 0 ]; then
    echo "❌ Cobertura insuficiente o tests fallidos. Push cancelado."
    echo "   Asegúrate de tener al menos 80% de cobertura."
    exit 1
fi

echo "✅ Cobertura adecuada. Continuando con el push..."
exit 0
```

**Instalación de hooks**:
```bash
# Hacer ejecutables
chmod +x .git/hooks/pre-commit
chmod +x .git/hooks/pre-push
```

### Ejemplo de Test Completo

```go
package fingerprint

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func TestExtractPeaks(t *testing.T) {
    tests := []struct {
        name           string
        spectrogram    [][]float64
        threshold      float64
        expectedPeaks  int
        expectError    bool
    }{
        {
            name: "normal spectrogram",
            spectrogram: [][]float64{
                {0.1, 0.5, 0.2},
                {0.3, 0.9, 0.1},
            },
            threshold: 0.5,
            expectedPeaks: 2,
            expectError: false,
        },
        {
            name: "empty spectrogram",
            spectrogram: [][]float64{},
            threshold: 0.5,
            expectedPeaks: 0,
            expectError: true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            peaks, err := ExtractPeaks(tt.spectrogram, tt.threshold)

            if tt.expectError {
                assert.Error(t, err)
            } else {
                assert.NoError(t, err)
                assert.Len(t, peaks, tt.expectedPeaks)
            }
        })
    }
}
```

## Configuración

### Variables de Entorno

```bash
# Puerto del servidor (default: 8080)
export SHAZAM_PORT=8080

# Ruta al índice de base de datos (default: ./index.db)
export SHAZAM_INDEX_PATH=./index.db

# Nivel de log: debug, info, warn, error (default: info)
export SHAZAM_LOG_LEVEL=info

# Umbral de confianza mínimo para matches (default: 0.40)
export SHAZAM_CONFIDENCE_THRESHOLD=0.40
```

### Archivo de Configuración (config.yaml)

```yaml
server:
  port: 8080
  host: "0.0.0.0"
  max_upload_size: 52428800  # 50MB
  read_timeout: 60           # 60 segundos
  write_timeout: 120         # 120 segundos
  idle_timeout: 240          # 240 segundos

indexer:
  sample_rate: 44100
  window_size: 4096
  hop_size: 512
  peak_threshold: 0.5
  hash_fan_value: 5
  max_audio_duration: 45     # Procesa solo los primeros 45 segundos de cada canción
  num_workers: 0             # 0 = auto-detectar núcleos de CPU
  save_interval: 50          # Guardar checkpoint cada N canciones

matcher:
  confidence_threshold: 0.40  # 40% mínimo (ajustado para reducir falsos positivos)
  min_matches_required: 20    # Mínimo 20 fingerprints alineados
  bin_size: 0.2               # Tamaño del bin para histograma de offsets (segundos)
  max_candidates: 10
```

## Rendimiento Esperado

- **Indexación**:
  - Procesamiento paralelo con múltiples workers (auto-detecta núcleos de CPU)
  - Solo procesa los primeros 45 segundos de cada canción (suficiente para fingerprint único)
  - Checkpoints automáticos cada 50 canciones para recuperación ante fallos
- **Consulta**:
  - Fragmento de 5-10 segundos: ~3-8 segundos
  - Fragmento de 30 segundos: ~10-20 segundos
  - Fragmentos más largos se recortan automáticamente a 45 segundos
- **Memoria**: ~50-100MB por 1000 canciones indexadas
- **Precisión**: >85% con fragmentos de 5+ segundos sin ruido extremo
- **Límites del servidor**:
  - Tamaño máximo de archivo: 50MB
  - Timeout de lectura: 60 segundos
  - Timeout de escritura: 120 segundos
  - Timeout de inactividad: 240 segundos
  - Timeout de FFmpeg: 5 minutos por archivo
  - Graceful shutdown con timeout de 30 segundos

## Formatos de Audio Soportados

- MP3 (MPEG-1/2 Audio Layer III)
- WAV (Waveform Audio File Format)
- FLAC (Free Lossless Audio Codec)
- OGG (Ogg Vorbis)
- M4A (MPEG-4 Audio)

## Limitaciones Conocidas

- No identifica versiones en vivo vs estudio (son huellas diferentes)
- Requiere fragmentos de al menos 5-10 segundos para resultados confiables
- Sensible a pitch shifting extremo (cambios de tono >5%)
- No funciona con canciones no indexadas previamente
- Canciones muy similares del mismo género pueden generar falsos positivos marginales

## Troubleshooting

### Error: "ffmpeg: executable file not found in $PATH"

**Problema**: FFmpeg no está instalado en el sistema.

**Solución**:
```bash
# Ubuntu/Debian/WSL
sudo apt-get update
sudo apt-get install -y ffmpeg

# Verificar instalación
ffmpeg -version
```

### Error: "audio decoding failed"

**Posibles causas**:
1. Archivo de audio corrupto
2. Formato no soportado (verificar que sea MP3, WAV, FLAC, OGG o M4A)
3. FFmpeg no puede leer el archivo

**Solución**:
```bash
# Probar manualmente con FFmpeg
ffmpeg -i tu_archivo.mp3 -f null -

# Si falla, el archivo puede estar corrupto
```

### Error: "no match found" con fragmentos válidos

**Posibles causas**:
1. La canción no está indexada
2. Fragmento muy corto (<5 segundos)
3. Mucho ruido de fondo
4. Fragmento de una versión diferente (remix, cover, live)

**Solución**:
```bash
# Verificar que la canción está indexada
./bin/shazam index -v

# Usar fragmentos más largos (10-15 segundos)
# Asegurar buena calidad de audio (sin ruido)
```

### Falsos positivos: Match incorrecto con alta confianza

**Posibles causas**:
1. Canciones muy similares en la base de datos (mismo género, patrones similares)
2. Fragmento con poca variación musical (intros, outros, silencios)
3. Base de datos muy pequeña (pocas canciones para discriminar)

**Solución**:
1. Usar fragmentos de partes más distintivas de la canción (no intros genéricos)
2. Aumentar `min_matches_required` en la configuración si persiste el problema
3. Verificar que el fragmento tiene suficiente contenido musical (no silencio)

El sistema usa un algoritmo de scoring robusto que considera:
- Ratio de fingerprints coincidentes
- Ratio de alineación (penaliza matches dispersos)
- Cantidad absoluta de matches

### Performance: Procesamiento muy lento

**Solución**:
1. Usar fragmentos más cortos (5-15 segundos en lugar de minutos completos)
2. Reducir la resolución del espectrograma (modificar `window_size` y `hop_size`)
3. Verificar que no hay otros procesos consumiendo CPU

### Timeout: "context deadline exceeded"

**Problema**: El procesamiento toma más tiempo que los timeouts configurados.

**Solución**: Los timeouts actuales son generosos (60s read, 120s write). Si necesitas más:

Editar `cmd/shazam/main.go`:
```go
server := &http.Server{
    ReadTimeout:  120 * time.Second,  // Duplicar
    WriteTimeout: 240 * time.Second,  // Duplicar
}
```

Recompilar:
```bash
make build
```

## Roadmap

### ✅ Fase 1: Fundamentos (COMPLETADO)
- [x] Configuración inicial del proyecto (go.mod, estructura de carpetas)
- [x] Implementación del algoritmo de fingerprinting básico
  - [x] FFT y análisis espectral
  - [x] Extracción de peaks
  - [x] Generación de hashes
  - [x] **Tests unitarios con cobertura completa**
- [x] Base de datos en memoria
  - [x] Estructura de índice
  - [x] Persistencia a disco (gob)
  - [x] **Tests unitarios con >80% cobertura**
- [x] Indexador de biblioteca musical
  - [x] Procesamiento de archivos de audio multi-formato
  - [x] Construcción del índice
  - [x] **Tests con fixtures de audio**

### ✅ Fase 2: API REST (COMPLETADO)
- [x] API REST con endpoint de identificación
  - [x] Handler de upload
  - [x] Matching de fragmentos
  - [x] Respuestas JSON
  - [x] **Tests de integración con httptest**
- [x] Sistema de logging estructurado (logrus)
- [x] Manejo de errores robusto
- [x] Timeouts configurados (60s read, 120s write, 240s idle)
- [x] Límite de tamaño de archivo (20MB)

### ✅ Fase 3: Calidad y CLI (COMPLETADO)
- [x] CLI completo con cobra (comandos: index, serve)
- [x] Tests unitarios para todos los componentes
- [x] Git hooks disponibles (pre-commit, pre-push)
- [x] Makefile con comandos útiles
- [x] Documentación completa (README)
- [x] Proyecto compilable y funcional

### 📋 Fase 4: Mejoras Futuras (Opcional)
- [ ] Frontend web simple para pruebas
- [ ] Modo de captura desde micrófono en tiempo real
- [ ] Soporte para actualización incremental del índice
- [ ] Docker container y Docker Compose
- [ ] CI/CD pipeline con GitHub Actions
- [ ] Métricas de rendimiento (Prometheus/Grafana)
- [ ] Benchmarks y optimización adicional
- [ ] API de estadísticas del índice
- [ ] Soporte para múltiples índices simultáneos

## Contribución

Este es un proyecto educativo. Sugerencias y mejoras son bienvenidas.

## Licencia

MIT License

## Referencias Técnicas

- [An Industrial-Strength Audio Search Algorithm](https://www.ee.columbia.edu/~dpwe/papers/Wang03-shazam.pdf) - Paper original de Shazam
- [How does Shazam work](https://www.toptal.com/algorithms/shazam-it-music-processing-fingerprinting-and-recognition) - Explicación detallada del algoritmo
- [Audio Fingerprinting with Python and Numpy](https://willdrevo.com/fingerprinting-and-audio-recognition-with-python/) - Implementación de referencia

## Notas de Desarrollo

### Bibliotecas de Go Recomendadas

- `github.com/gorilla/mux` - Router HTTP
- `github.com/madelynnblue/go-dsp/fft` - FFT para análisis espectral
- `github.com/go-audio/audio` - Procesamiento de audio
- `github.com/dhowden/tag` - Extracción de metadata ID3
- `github.com/sirupsen/logrus` - Logging estructurado

### Optimizaciones Implementadas

- Procesamiento paralelo con GoRoutines durante indexación (configurable con `--workers`)
- Límite de duración de audio (45s) para reducir memoria y tiempo de procesamiento
- Checkpoints durante indexación para recuperación ante fallos
- Graceful shutdown del servidor con manejo de señales
- Panic recovery middleware para estabilidad del servidor
- Límites de memoria en queries para evitar OOM

### Optimizaciones Futuras

- Implementar cache LRU para búsquedas frecuentes
- Compresión del índice en disco
- Sharding del índice para colecciones muy grandes
