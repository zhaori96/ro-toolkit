# GRF Encryption - Análise e Compatibilidade

## ⚠️ IMPORTANTE: Compatibilidade com Cliente Oficial

**GRFs encriptados NÃO funcionam com o cliente oficial do Ragnarok Online.**

A encriptação de GRFs é uma feature **exclusiva para servidores privados** que requer:
1. Modificação do executável do jogo (ragexe.exe)
2. Distribuição de cliente customizado aos jogadores
3. Gerenciamento de chaves de encriptação

## 🔍 Como Funciona a Encriptação

### Arquivo Marcador: `__encryption.info`

Quando um GRF está encriptado, ele contém um arquivo especial:
- **Nome**: `__encryption.info` (ou `root\__encryption.info` para RGZ)
- **Conteúdo**: 4 bytes contendo o CRC32 da chave de encriptação
- **Visibilidade**: Oculto da listagem normal (flag Modification.Removed)

### Header Key

O header do GRF contém um campo "Key" de 14 bytes:
- **Não-encriptado**: `{0,0,0,0,0,0,0,0,0,0,0,0,0,0}` (zeros)
- **Encriptado**: `{1,2,3,4,5,6,7,8,9,10,11,12,13,14}` (padrão GRFEditor)

Este campo indica se o GRF **suporta** encriptação, mas não é a chave em si.

### Chave de Encriptação

- **Tamanho**: 256 bytes
- **Armazenamento**: NO CLIENTE (ragexe.exe patcheado)
- **Verificação**: CRC32 da chave deve coincidir com `__encryption.info`

### Flags de Encriptação

Cada arquivo no GRF tem uma flag indicando se está encriptado:
- **0x01**: Arquivo normal (não-encriptado)
- **0x03**: MIXCRYPT encryption (flag 0x02 ativa)
- **0x05**: DES encryption (flag 0x04 ativa)

## 🎯 Casos de Uso

### Caso 1: Cliente Oficial da Gravity
```
✅ USE: GRFs não-encriptados
❌ NÃO USE: Encriptação
```
O cliente oficial **não suporta** GRFs encriptados.

### Caso 2: Servidor Privado (Distribuição Pública)
```
⚠️ CONSIDERE: Encriptação opcional
```
**Prós**:
- Protege conteúdo customizado
- Dificulta cópia por outros servidores

**Contras**:
- Requer distribuir cliente modificado
- Jogadores podem desconfiar de executáveis modificados
- Mais complexidade na manutenção

### Caso 3: Desenvolvimento/Testes
```
✅ RECOMENDADO: GRFs não-encriptados
```
Facilita debugging e compatibilidade com ferramentas.

## 🛠️ Implementação no RO Toolkit

### Status Atual

**Leitura (Decriptação)**: ✅ **100% funcional**
- Suporta DES (flag 0x05)
- Suporta MIXCRYPT (flag 0x03)
- Testado com 196.203 arquivos reais

**Escrita (Encriptação)**: ⚠️ **Não implementada propositalmente**

### Por Que Não Implementamos Escrita com Encriptação?

1. **Incompatível com cliente oficial**: A maioria dos usuários quer GRFs que funcionem com o cliente oficial

2. **Requer distribuição de cliente modificado**: Isso está fora do escopo desta biblioteca

3. **Complexidade adicional**: Gerenciamento de chaves, patch do cliente, etc.

4. **Alternativas melhores**:
   - Para proteção: Use obfuscação de nomes, compressão forte
   - Para customização: Distribua apenas as diferenças (patches/THOR)

### Se Você REALMENTE Precisa de Encriptação

Para implementar:

1. **Gerar chave de 256 bytes**:
   ```go
   key := make([]byte, 256)
   rand.Read(key)
   ```

2. **Calcular CRC32**:
   ```go
   crc := crc32.ChecksumIEEE(key)
   ```

3. **Adicionar arquivo marcador**:
   ```go
   writer.Add("__encryption.info", []byte{
       byte(crc), byte(crc>>8), byte(crc>>16), byte(crc>>24),
   })
   ```

4. **Encriptar arquivos individuais** usando `internal/crypt/gravity_des.go`

5. **Modificar cliente** para incluir a chave

## 📚 Referências

- **GRFEditor**: `.local/GRFEditor/GRF/Core/GrfHeader.cs` (linhas 85, 114-116)
- **OpenKore**: `grftool/lib/grfcrypt.c`
- **Encryption Dialog**: `.local/GRFEditor/GRFEditor/WPF/EncryptorDialog.xaml.cs`

## 🎓 Conclusão

Para a **maioria dos casos de uso**, incluindo:
- Desenvolvimento de ferramentas
- Modificações para cliente oficial
- Testes e debugging

**Use GRFs não-encriptados**. O RO Toolkit cria GRFs compatíveis com o cliente oficial por padrão.

Se você está desenvolvendo um servidor privado e **realmente** precisa de encriptação, estude as referências acima e implemente por sua conta e risco. Lembre-se que isso requer modificar e distribuir um cliente customizado.
