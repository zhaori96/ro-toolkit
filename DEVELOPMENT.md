# Guia de Desenvolvimento

Este documento contém informações técnicas úteis para desenvolvedores trabalhando no RO Toolkit.

## 🛠️ Comandos Úteis

### Build e Testes

```bash
# Compilar CLI tools
make build

# Rodar testes
make test

# Testes com coverage
make test-coverage

# Linter
make lint

# Formatar código
make fmt
```

### Uso das Ferramentas CLI

```bash
# grf-tool
./bin/grf-tool info data.grf
./bin/grf-tool list data.grf
./bin/grf-tool extract data.grf "data/sprite/npc/1_m_01.spr" output.spr

# sprite-tool
./bin/sprite-tool info sprite.spr
./bin/sprite-tool convert sprite.spr output.png
./bin/sprite-tool extract sprite.spr 0 frame0.png

# Examples
cd examples/list-grf && go run main.go /path/to/data.grf
cd examples/render-act && go run main.go sprite.spr animation.act 0 0
```

## 💡 Conceitos Técnicos

### Leitura de Binários

```go
import "encoding/binary"

// Little-endian (usado pelo RO)
value := binary.LittleEndian.Uint32(data[0:4])
```

### Decompressão Zlib

```go
import "compress/zlib"

reader, _ := zlib.NewReader(bytes.NewReader(compressed))
decompressed, _ := io.ReadAll(reader)
```

### RLE Decode (SPR)

- Byte < 0: Repetir próximo byte |value| vezes
- Byte >= 0: Copiar próximos (value) bytes literalmente

### Conversão de Imagem

```go
import "image"
import "image/color"

// Indexed8 -> RGBA
img := image.NewRGBA(bounds)
for i, palIndex := range pixels {
    img.Set(x, y, palette[palIndex])
}
```

## 🐛 Problemas Conhecidos

### Offset do File Table (GRF)

- Arquivo table offset é relativo ao fim do header (HeaderSize + FileTableOffset)
- Offsets dos arquivos individuais também precisam somar HeaderSize

### Flip Vertical de Sprites

- SPR armazena pixels de baixo para cima (bottom-to-top)
- Ao exportar PNG, precisa flipar verticalmente

### Versões de Formato

- **GRF**: Versão 0x200 usa Seed diferente
- **SPR**: v2.0 não tem RLE, v2.1+ tem
- **ACT**: Muitas versões (2.0-2.5) com campos diferentes

## 📝 Filosofia de Design

1. **Simplicidade** - APIs limpas e mínimas
2. **Performance** - Algoritmos e estruturas eficientes
3. **Segurança** - Validar todos os inputs, tratar todos os erros
4. **Compatibilidade** - Suportar todas as versões de GRF/SPR/ACT
5. **Documentação** - Todas as APIs públicas documentadas
6. **Testes** - Meta de >80% coverage
7. **Zero Dependências** - Apenas stdlib do Go

## 🏗️ Padrões de Código

### Error Handling

```go
// Sempre retornar erros, nunca panic
if err != nil {
    return fmt.Errorf("contexto: %w", err)
}

// Custom errors
var ErrInvalidGrf = errors.New("invalid GRF file")
```

### Estrutura de Pacotes

```go
// Public API em arquivo principal (grf.go)
type Archive struct { ... }
func Open() (*Archive, error) { ... }

// Types em arquivos separados (header.go, entry.go)
type Header struct { ... }
type Entry struct { ... }

// Internal helpers não exportados
func (a *Archive) readHeader() error { ... }
```

## 🎓 Aprendizados do Projeto

### Parser de GRF

- File table está comprimido com zlib
- Entries têm filename null-terminated
- Precisa calcular offsets corretamente (HeaderSize + offset)

### Go Internals

- `internal/` deve ficar na raiz do projeto, não em `pkg/`
- Pacotes em `internal/` só podem ser importados pelo mesmo módulo
- Imports: `github.com/zhaori96/ro-toolkit/internal/compress`

### Build System

- Makefile facilita desenvolvimento
- Go build é rápido e cross-platform
- `go build ./...` compila todos os pacotes

## 📚 Recursos de Referência

### Código Existente

- **GRFEditor** (C#) - `/home/leonardo/Projects/ro/GRFEditor`
  - Implementação de referência para GRF/SPR/ACT
  - Útil para entender formato binário
  - Ver: `GRF/Core/`, `GRF/FileFormats/`

### Documentação de Formatos

- Veja [docs/formats/](docs/formats/) no projeto para specs detalhadas
- [ARCHITECTURE.md](ARCHITECTURE.md) tem diagramas de data flow
- Para detalhes técnicos dos formatos de arquivo, consulte a documentação em `docs/formats/`

## 🔍 Debugging

### Inspecionar Arquivos Binários

```bash
# Hexdump
xxd -l 100 file.grf

# Primeiros bytes
head -c 100 file.grf | xxd
```

### Logs de Debug

```go
import "log"

// Durante desenvolvimento
log.Printf("Header: %+v", header)
```

## 🧪 Testes

### Estrutura de Testes

```go
func TestDecode(t *testing.T) {
    data := []byte{...}
    result, err := Decode(data)

    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    if result.Version != 0x201 {
        t.Errorf("expected version 0x201, got 0x%x", result.Version)
    }
}
```

### Test Coverage

```bash
# Rodar com coverage
go test -coverprofile=coverage.out ./...

# Ver coverage no browser
go tool cover -html=coverage.out
```

## 🚀 Fluxo de Release (Sprint 4)

1. **Verificar qualidade**  
   - `make fmt && make vet && make lint` (lint executa `go vet`)  
   - `make test-coverage` e garantir cobertura ≥81.9%
2. **Atualizar metadados**  
   - Ajustar versão em `STATUS.md` e notas de release  
   - Revisar `README.md` para refletir métricas e funcionalidades do release
3. **Gerar artefatos**  
   - `make clean && make build` para binários em `bin/`  
   - Validar execução dos CLIs principais (`grf-tool`, `sprite-tool`, `grf-create`, `pal-tool`)
4. **Empacotar e publicar**  
   - Criar tag `v0.1.0` no Git  
   - Anexar binários gerados e coverage report (opcional) na publicação
