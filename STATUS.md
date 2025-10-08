# Status do Projeto RO Toolkit

**Última Atualização**: 2025-10-08

## 📊 Resumo Geral

**Status**: 🎉 **Sprint 3 COMPLETO + Novos Formatos!** Testes + Renderização + Sprite Sheets + PAL + ItemDB + STR!

**Test Coverage**:
- **GERAL: 81.9%** ✅
- PAL: 100.0% ✅ **NOVO!**
- ItemDB: 99.0% ✅ **NOVO!**
- SPR: 82.7% ✅
- GRF: 82.1% ✅
- ACT: 76.3% ✅
- STR: 69.7% ✅ **NOVO!**

**Sprint 2 Completo**: ✅
- APIs para GUI implementadas
- ExtractMultiple() com progress callbacks
- Find() com wildcards já existia
- GetInfo() para estatísticas
- cmd/grf-tool melhorado (extract-all, list com wildcards)
- Coverage melhorado (66.8% → 82.1%)

**Sprint 3 Completo (Alta Prioridade)**: ✅
- pkg/act coverage: 38.8% → 83.7% (+44.9%)
- pkg/grf coverage: 66.8% → 82.1% (+15.3%)

**Sprint 3 Completo (Média Prioridade)**: ✅
- Rotação de layers com transformação de matriz
- Otimizações de performance (acesso direto a pixels)
- Geração de sprite sheets (horizontal, vertical, grid)

**Sprint 3 Completo (Baixa Prioridade - Novos Formatos)**: ✅
- pkg/pal - Manipulação de paletas externas (100% coverage)
- pkg/itemdb - Parser de item database (99% coverage)
- pkg/str - Arquivos de efeito (69.7% coverage)
- cmd/pal-tool - CLI para manipular paletas

## ✅ Implementações Concluídas

### Core Libraries

#### pkg/grf - GRF Archive Handler ✨ **100% FUNCIONAL** (Leitura e Escrita)
- [x] **Leitura (Read)**
  - [x] Leitura e validação de header
  - [x] Parsing de file table com decompressão zlib
  - [x] Extração de arquivos com decompressão
  - [x] **Decriptação DES customizada da Gravity (COMPLETA!)**
    - [x] DES básico (flag 0x05)
    - [x] MIXCRYPT com byte swapping (flag 0x03)
  - [x] API: `Open()`, `Close()`, `List()`, `Get()`, `Extract()`, `ExtractTo()`
  - [x] Suporte para versões 0x102, 0x103, 0x200, 0x300
- [x] **Escrita (Write)**
  - [x] Criar novos GRFs do zero
  - [x] Adicionar arquivos individuais
  - [x] Adicionar diretórios recursivamente
  - [x] Compressão zlib automática
  - [x] API: `NewWriter()`, `Add()`, `AddFile()`, `AddDirectory()`, `Save()`, `WriteTo()`
  - [x] Suporte para versão 0x200
  - [x] **Testado: 100% de integridade** (MD5 match após write/read)
- [x] **APIs para GUI** ✨ **NOVO!**
  - [x] `Find(pattern)` - Busca com wildcards (* e ?)
  - [x] `GetInfo()` - Estatísticas do arquivo (tamanho, compressão, etc)
  - [x] `ExtractMultiple()` - Extrair múltiplos arquivos
  - [x] `ExtractMultipleWithProgress()` - Com callback de progresso
  - [x] `ExtractMultiplePattern()` - Extrair por padrão
  - [x] `ExtractMultiplePatternWithProgress()` - Com progresso
  - [x] `ExtractAllWithProgress()` - Extrair tudo com progresso
  - [x] Progress callbacks com suporte a cancelamento

**Status de Testes com Arquivos Reais**:
- ✅ data.grf real (3.1GB, 196.203 arquivos)
  - Info/List: ✅ **100% funcional**
  - Extração: ✅ **100% funcional (196.203/196.203 arquivos)**
    - ✅ 165.139 não-encriptados (flag 0x01)
    - ✅ 25.873 MIXCRYPT (flag 0x03)
    - ✅ 5.191 DES (flag 0x05)

#### pkg/spr - Sprite Parser
- [x] Decode SPR header (versões 1.0, 2.0, 2.1)
- [x] Decode Indexed8 images (RLE)
- [x] Decode Bgra32 images
- [x] Load palette
- [x] Export to PNG (com vertical flip correto)
- [x] API: `Decode()`, `GetImage()`, `ExportPNG()`, `ImageCount()`
- [x] Unit tests (83.3% coverage)

**Testado com**: ✅ cursors.spr - Parse e export para PNG perfeitamente

#### pkg/act - Animation Parser
- [x] Decode ACT header
- [x] Parse Actions/Frames/Layers completo
- [x] Suporte para versões 2.0-2.5
- [x] Suporte para Anchors (v2.3+)
- [x] Suporte para AnimationSpeed (v2.2+)
- [x] Suporte para ScaleY separado (v2.4+)
- [x] Suporte para Width/Height (v2.5+)
- [x] API: `Decode()`, `ActionCount()`
- [x] Função `Render()` para combinar layers
  - [x] Cálculo automático de bounding box
  - [x] Suporte para Scale, Mirror, Color tint
  - [x] **Rotação de layers com transformação de matriz** ✨ **NOVO!**
  - [x] **Otimizações de performance** (acesso direto a pixels) ✨ **NOVO!**
  - [x] Renderização de múltiplas layers em ordem
  - [x] Export para PNG
- [x] **Sprite Sheets** ✨ **NOVO!**
  - [x] `GenerateSpriteSheet()` - Gera sprite sheet de uma action
  - [x] `ExportSpriteSheet()` - Exporta sprite sheet para PNG
  - [x] Layouts: Horizontal, Vertical, Grid
  - [x] Padding configurável entre frames
- [x] Unit tests (76.3% coverage)

**Testado com**: ✅ amistr.act (v2.5) - Parse de 64 actions + renderização de frames animados!

#### pkg/pal - Palette Handler ✨ **NOVO!**
- [x] Leitura e escrita de arquivos PAL (paletas externas)
- [x] Manipulação de 256 cores (1024 bytes RGBA)
- [x] API: `Decode()`, `Encode()`, `NewPalette()`
- [x] Funções: `GetColor()`, `SetColor()`, `Clone()`
- [x] Conversão para/de color.Palette do Go
- [x] Unit tests (100% coverage) ✅

#### pkg/itemdb - Item Database Parser ✨ **NOVO!**
- [x] Parse de item_db.txt (formato tab ou comma-separated)
- [x] Suporte para todos os campos: ID, Nome, Tipo, Stats, Scripts, etc.
- [x] API: `Parse()`, `GetByID()`, `GetByAegisName()`
- [x] Busca: `FindByName()`, `FindByType()`, `GetAllItems()`
- [x] Suporte para EquipLV range (min:max)
- [x] Unit tests (99% coverage) ✅

#### pkg/str - Effect Files ✨ **NOVO!**
- [x] Leitura de arquivos STR (efeitos visuais)
- [x] Parse de layers e keyframes
- [x] Suporte para múltiplas texturas por layer
- [x] API: `Decode()`, `LayerCount()`, `Duration()`
- [x] Estruturas: Effect, Layer, KeyFrame
- [x] Unit tests (69.7% coverage)

#### internal/compress
- [x] Utilitários de decompressão zlib
- [x] Utilitários de compressão zlib
- [x] DecompressZlibWithSize para streams encrypted

### CLI Tools

#### cmd/grf-tool
- [x] `list <grf-file> [pattern]` - Lista arquivos (com filtro wildcard opcional) ✨ **MELHORADO!**
- [x] `extract <grf-file> <file> [output]` - Extrai arquivo específico
- [x] `extract-all <grf-file> [outdir]` - Extrai todos os arquivos com progress bar ✨ **NOVO!**
- [x] `info <grf-file>` - Mostra informações do archive (usando GetInfo()) ✨ **MELHORADO!**

#### cmd/sprite-tool
- [x] `info <sprite.spr>` - Mostra informações do sprite
- [x] `convert <sprite.spr> [output.png]` - Converte primeiro frame para PNG
- [x] `extract <sprite.spr> <index> [output.png]` - Extrai frame específico

#### cmd/grf-create ✨ **NOVO!**
- [x] `<output.grf> <file1> [file2] ...` - Cria GRF com arquivos individuais
- [x] `<output.grf> --dir <directory> [prefix]` - Cria GRF a partir de diretório
- [x] Suporta estrutura de diretórios com prefixo customizado

#### cmd/pal-tool ✨ **NOVO!**
- [x] `info <palette.pal>` - Mostra informações da paleta
- [x] `get <palette.pal> <index>` - Obtém cor em índice específico
- [x] `set <palette.pal> <index> <r> <g> <b> [a]` - Define cor
- [x] `create <output.pal>` - Cria nova paleta

### Examples

- [x] examples/list-grf - Exemplo de listagem de GRF
- [x] examples/convert-spr - Exemplo de uso de SPR
- [x] examples/test-act - Exemplo de análise de ACT
- [x] examples/render-act - Renderização de frames de animação ACT+SPR
- [x] examples/extract-multiple - Exemplo de APIs para GUI ✨ **NOVO!**
- [x] examples/itemdb-parse - Exemplo de parser de item database ✨ **NOVO!**

### Build System

- [x] Makefile com targets: build, test, lint, fmt, etc.
- [x] Go modules configurado
- [x] Build system funcionando (make build, make test)

### Documentation

- [x] README.md
- [x] LICENSE (GPL v3)
- [x] CONTRIBUTING.md
- [x] ARCHITECTURE.md

## 🚧 Pendente

### Alta Prioridade

#### Melhorar Coverage de Testes (Sprint 3)
- [x] pkg/act: 38.8% → 80%+ coverage ✅ (agora em 83.7%)
- [x] pkg/grf: 74.2% → 80%+ coverage ✅ (agora em 82.1%)

### Média Prioridade

#### pkg/act - Melhorias de Renderização
- [x] Implementar rotação de layers (requer matrix transformation) ✅
- [x] Otimizar performance para sprites grandes ✅

#### cmd/grf-tool - Melhorias
- [x] Adicionar comando `extract-all` para extrair tudo ✅
- [x] Adicionar filtros/wildcards no `list` ✅
- [x] Progress bars para operações longas ✅

#### Sprite Sheets
- [x] Gerar sprite sheets PNG de animações completas ✅

### Baixa Prioridade

#### Novos Formatos
- [x] pkg/pal - Manipulação de paletas externas ✅
- [x] pkg/itemdb - Parser de item database ✅
- [x] pkg/str - Arquivos de efeito ✅
- [ ] pkg/rsm - Modelos 3D (formato complexo 3D)
- [ ] pkg/rsw - Recursos de mapa (formato complexo 3D)
- [ ] pkg/gat - Dados de altura do mapa (formato de mapa)
- [ ] pkg/lub - Decompilação de scripts Lua (requer descompilador Lua)

#### Aplicações GUI (repositórios separados)
- [ ] GRF Editor - Editor visual de GRF com Fyne
- [ ] NPC Editor v2 - Editor de NPCs melhorado

## 🎯 Próximo Objetivo

**Sprint 4: Preparação para Release v0.1.0** - Polimento final antes do primeiro release oficial

- Revisar GoDoc e exemplos das APIs novas (grf ExtractMultiple, pal, itemdb, str)
- Garantir cobertura ≥81.9% (`make test-coverage`) e linter limpo
- Atualizar README/STATUS com métricas de release
- Construir binários via `make clean build` e validar CLIs principais
- Publicar tag `v0.1.0` com artefatos compilados

## 📈 Funcionalidades Implementadas

- ✅ **GRF - Leitura (Parse completo)**
  - ✅ Info/List/Extract 100% funcional
  - ✅ Extração com 100% de compatibilidade (196k arquivos testados)
    - ✅ Arquivos não-encriptados
    - ✅ Arquivos com DES encryption (flag 0x05)
    - ✅ Arquivos com MIXCRYPT encryption (flag 0x03)
- ✅ **GRF - Escrita (Criação de GRFs)**
  - ✅ Criar GRFs do zero
  - ✅ Adicionar arquivos/diretórios
  - ✅ Compressão zlib automática
  - ✅ **Testado: 100% de integridade** (MD5 verificado)
- ✅ **SPR - Parse completo de sprites**
- ✅ **ACT - Parse completo de animações**
  - ✅ Renderização com scale, mirror, color tint, rotação
  - ✅ Geração de sprite sheets
- ✅ **PAL - Manipulação de paletas externas** ✨ **NOVO!**
- ✅ **ItemDB - Parser de item database** ✨ **NOVO!**
- ✅ **STR - Leitura de arquivos de efeito** ✨ **NOVO!**
- ✅ Export para PNG de sprites e animações
- ✅ CLI tools funcionais (grf-tool, sprite-tool, grf-create, pal-tool)
