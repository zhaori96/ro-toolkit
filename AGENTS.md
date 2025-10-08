# Claude Code - Diretrizes do Projeto

Este arquivo contém as diretrizes que devem ser seguidas ao trabalhar com Claude Code neste projeto.

## 🎯 Visão Geral do Projeto

**Objetivo:** Criar um ecossistema moderno de ferramentas para a comunidade de servidores privados de Ragnarok Online, substituindo ferramentas antigas, Windows-only e muitas vezes infectadas com vírus.

**Estratégia:**
1. **ro-toolkit** - Biblioteca Go + CLI para manipular arquivos de recursos do RO (.grf, .spr, .act, etc.)
2. **Aplicações GUI separadas** - GRF Editor, NPC Editor v2, etc. em repositórios próprios que importam ro-toolkit
3. **Moderno, cross-platform, limpo** - Funciona em Windows/Linux/macOS, código bem organizado, zero dependências externas

## ⚠️ Diretrizes Importantes

### Geração de Arquivos

**IMPORTANTE**: NÃO gere arquivos `.md` (markdown) automaticamente sem que seja explicitamente solicitado.

- ❌ Nunca crie documentação, READMEs ou arquivos de especificação sem pedido explícito
- ✅ Sempre pergunte antes de criar novos arquivos de documentação
- ✅ Apenas adicione código, testes e arquivos de implementação quando solicitado

### Uso de Recursos

**IMPORTANTE**: NÃO use ferramentas ou recursos que vão consumir limites desnecessariamente.

- ❌ Evite usar WebSearch ou WebFetch sem necessidade real
- ❌ Não faça buscas especulativas ou "por garantia"
- ✅ Use apenas quando for essencial para completar a tarefa
- ✅ Prefira consultar documentação local quando disponível

### Ferramentas e Buscas

- ❌ Não use o Agent tool para buscas simples que podem ser feitas com Grep/Glob
- ❌ Não faça múltiplas buscas paralelas "especulativas"
- ✅ Use Grep/Glob para buscas diretas de código
- ✅ Use Read para ler arquivos conhecidos
- ✅ Seja cirúrgico e direto nas buscas

### Comunicação

- ✅ Seja conciso e direto nas respostas
- ✅ Evite preambles desnecessários ("Aqui está...", "Vou fazer...")
- ✅ Foque no resultado, não no processo
- ❌ Não adicione resumos ou explicações não solicitadas

### Git e Commits

**IMPORTANTE**: Sobre commits e autoria:

- ✅ Use SEMPRE o usuário configurado no repositório local ou global do git
- ❌ NUNCA adicione `Co-Authored-By: Claude <noreply@anthropic.com>`
- ❌ NUNCA adicione assinaturas ou co-autoria do Claude
- ❌ NUNCA adicione "Generated with Claude Code" ou similares
- ✅ Commits devem ter apenas o autor humano configurado no git
- ✅ Mensagens de commit devem ser diretas e descritivas

## 📂 Estrutura de Documentação

### Onde Encontrar Informações

- **[STATUS.md](STATUS.md)** - Status atual do projeto, features implementadas e pendentes
- **[ARCHITECTURE.md](ARCHITECTURE.md)** - Decisões arquiteturais e estrutura do projeto
- **[DEVELOPMENT.md](DEVELOPMENT.md)** - Notas técnicas, comandos úteis, padrões de código
- **[docs/formats/](docs/formats/)** - Especificações detalhadas dos formatos de arquivo RO
- **[README.md](README.md)** - Visão geral e quick start do projeto
- **[CONTRIBUTING.md](CONTRIBUTING.md)** - Guia para contribuidores

### Quando Atualizar Documentação

- **STATUS.md**: Quando completar features ou identificar novos problemas
- **ARCHITECTURE.md**: Quando houver mudanças estruturais significativas
- **DEVELOPMENT.md**: Quando descobrir novos padrões ou técnicas úteis
- **Outros**: Apenas quando explicitamente solicitado

## 🎯 Filosofia de Desenvolvimento

1. **Simplicidade** - APIs limpas e mínimas
2. **Performance** - Algoritmos e estruturas eficientes
3. **Segurança** - Validar todos os inputs, tratar todos os erros
4. **Compatibilidade** - Suportar todas as versões de formatos RO
5. **Documentação** - Apenas APIs públicas (via GoDoc)
6. **Testes** - Meta de >80% coverage
7. **Zero Dependências** - Apenas stdlib do Go

## 🛠️ Comandos Rápidos

```bash
make build              # Compilar CLI tools
make test               # Rodar testes
make test-coverage      # Testes com coverage
make lint               # Linter
make fmt                # Formatar código
```

Para mais comandos, consulte [DEVELOPMENT.md](DEVELOPMENT.md).

## 📋 Detalhes do Projeto

- **GitHub**: zhaori96/ro-toolkit
- **Licença**: GPL v3
- **Go Version**: 1.25.1
- **Versão Atual**: v0.0.1
- **Versionamento**: Unificado (biblioteca e CLI juntos)

## 🔗 Links Úteis

- **Código de Referência**: `/home/leonardo/Projects/ro/GRFEditor` (C# implementation)
- **Specs de Formatos**: [docs/formats/](docs/formats/)
- **Arquitetura**: [ARCHITECTURE.md](ARCHITECTURE.md)

---

**Última Atualização**: 2025-10-08
**Para status detalhado do projeto, consulte [STATUS.md](STATUS.md)**
