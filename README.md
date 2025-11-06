# 💬 Chat Server com Go

Sistema de chat multiplataforma desenvolvido em Go, com suporte para múltiplos usuários, mensagens privadas e bots com respostas automáticas.

## 📋 Descrição do Projeto

Este projeto implementa um servidor de chat completo baseado em Go, utilizando goroutines e canais para gerenciar comunicação concorrente entre múltiplos clientes. O sistema suporta:

- ✅ Múltiplas conexões simultâneas
- ✅ Mensagens públicas e privadas
- ✅ Bots com respostas automáticas
- ✅ Sistema de apelidos (nicknames)
- ✅ Comandos interativos

## 🏗️ Arquitetura

O projeto é composto por três componentes principais:

### 1. **server.go** - Servidor Central
Responsável por:
- Gerenciar conexões TCP na porta 3000
- Rotear mensagens entre clientes
- Distinguir entre usuários e bots
- Processar comandos (mudança de apelido, mensagens privadas, etc.)
- Logging de eventos

### 2. **client.go** - Cliente de Usuário
Permite que usuários:
- Se conectem ao servidor com apelido personalizado
- Enviem mensagens públicas e privadas
- Troquem de apelido durante a sessão
- Saiam graciosamente do chat

### 3. **bot.go** - Bot Inversor
Bot automatizado que:
- Se conecta como cliente especial
- Recebe mensagens públicas
- Inverte o texto recebido
- Responde automaticamente

## 🚀 Como Executar

### Pré-requisitos

- Go 1.21+ instalado ([Download](https://go.dev/dl/))
- Windows, Linux ou macOS

### Passo 1: Clonar/Criar o Projeto

```bash
mkdir chat-go
cd chat-go
go mod init chat-go
```

### Passo 2: Criar os Arquivos

Crie os três arquivos: `server.go`, `client.go` e `bot.go` com os códigos fornecidos.

### Passo 3: Executar o Sistema

**É necessário abrir 4 terminais diferentes:**

#### Terminal 1 - Iniciar o Servidor
```bash
go run server.go
```

#### Terminal 2 - Conectar Primeiro Cliente
```bash
go run client.go
# Digite o apelido quando solicitado
```

#### Terminal 3 - Conectar Segundo Cliente
```bash
go run client.go
# Digite outro apelido
```

#### Terminal 4 - Iniciar o Bot
```bash
go run bot.go
```

## 📖 Comandos Disponíveis

### No Cliente:

| Comando | Descrição | Exemplo |
|---------|-----------|---------|
| `\msg [mensagem]` | Enviar mensagem pública | `\msg Olá pessoal` |
| `\msg @[usuario] [mensagem]` | Enviar mensagem privada | `\msg @Kayke Como vai?` |
| `\changenick [novo_apelido]` | Trocar apelido | `\changenick GatoPreto` |
| `\exit` | Sair do chat | `\exit` |

## 📊 Requisitos Implementados

### ✅ Comandos no Servidor

- [x] **Entrada de usuário**: Logs exibem "Usuário @abc acabou de entrar"
- [x] **Entrada de bot**: Logs exibem "Bot @abc acabou de entrar"
- [x] **Mensagens públicas**: Exibe "@abc disse: ..." para todos os usuários
- [x] **Mensagens privadas**: Exibe "@abc disse em privado: ..." apenas para destinatário
- [x] **Saída de usuário**: Exibe "Usuário @abc saiu"
- [x] **Mudança de apelido**: Exibe "Usuário @abc agora é @xyz"

### ✅ Comandos no Cliente

- [x] Definição de nickname ao conectar
- [x] Comando `\changenick` para trocar apelido
- [x] Comando `\msg` para mensagens públicas e privadas
- [x] Comando `\exit` para desconectar
- [x] Interface com instruções claras

### ✅ Bot Inversor

- [x] Conexão identificada como bot
- [x] Recepção de mensagens públicas
- [x] Inversão automática do texto
- [x] Resposta pública com texto invertido
- [x] Logs detalhados no console

## 📸 Demonstração

### 🖥️ Terminal do Servidor

O servidor registra todos os eventos e mensagens:

<img width="825" height="289" alt="image" src="https://github.com/user-attachments/assets/85f96c9a-eb8c-4d89-8528-9a49e10dbb7c" />

**Logs exibidos:**
- Bot @InversorBot entrando no sistema
- Usuários @Kayke e @Bruna conectando
- Mensagens públicas sendo transmitidas
- Mensagem privada entre @Kayke e @Bruna
- Mudança de apelido de @Kayke para @GatoPreto
- Saída do usuário @GatoPreto

---

### 👤 Terminal do Cliente 1 (Kayke)

Cliente interagindo com comandos:

<img width="616" height="483" alt="image" src="https://github.com/user-attachments/assets/28a90d73-530e-4d3b-b39f-0b74ca27351f" />

**Ações realizadas:**
1. Conectou como @Kayke
2. Enviou mensagem pública "Olá pessoal"
3. Recebeu resposta invertida do bot
4. Enviou mensagem privada para @Bruna
5. Trocou apelido para @GatoPreto
6. Saiu do chat com `\exit`

---

### 👤 Terminal do Cliente 2 (Bruna)

Segundo cliente visualizando o chat:

<img width="623" height="389" alt="image" src="https://github.com/user-attachments/assets/11ac52fc-96e0-4b02-94e1-aa2e7d415ce3" />

**Eventos recebidos:**
- Notificação de entrada de @Kayke
- Mensagem pública de @Kayke
- Resposta invertida do bot
- Mensagem privada recebida de @Kayke
- Notificação de mudança de apelido
- Notificação de saída de @GatoPreto

---

### 🤖 Terminal do Bot

Bot processando e respondendo mensagens:

<img width="578" height="202" alt="image" src="https://github.com/user-attachments/assets/9d29655f-aeaa-4937-904d-c52ea22d9a8e" />

**Funcionamento:**
- Recebeu mensagem de @Kayke: "Olá pessoal"
- Inverteu para: "laossep álO"
- Enviou resposta automaticamente

## 🛠️ Tecnologias Utilizadas

- **Linguagem**: Go (Golang) 1.25.4
- **Bibliotecas padrão**:
  - `net`: Para conexões TCP
  - `bufio`: Para leitura de streams
  - `sync`: Para sincronização com Mutex
  - `strings`: Para manipulação de texto

## 🔧 Implementação Técnica

### Goroutines Utilizadas

O servidor utiliza múltiplas goroutines para operações concorrentes:

1. **broadcaster()**: Gerencia broadcast de mensagens públicas
2. **privateMessageHandler()**: Processa mensagens privadas
3. **nickChangeHandler()**: Gerencia mudanças de apelido
4. **handleConn()**: Uma goroutine por cliente conectado
5. **clientWriter()**: Envia mensagens para cada cliente

### Protocolo de Comunicação

Formato: `TIPO|COMANDO|DADOS`

**Mensagens do Cliente → Servidor:**
- `USER|CONNECT|NomeUsuario`
- `BOT|CONNECT|NomeBot`
- `USER|MSG_PUBLIC|Mensagem`
- `USER|MSG_PRIVATE|Destinatario|Mensagem`
- `USER|CHANGENICK|NovoNome`
- `USER|DISCONNECT|`

**Mensagens do Servidor → Cliente:**
- Notificações de eventos
- Mensagens de outros usuários
- Mensagens privadas direcionadas

### Estrutura de Dados Principal

```go
type ClientInfo struct {
    conn    net.Conn
    apelido string
    isBot   bool
    ch      chan string
}
```

## 🧪 Casos de Teste

### Teste 1: Conexão Múltipla
- ✅ Servidor aceita múltiplas conexões simultâneas
- ✅ Notifica todos sobre novas entradas

### Teste 2: Mensagens Públicas
- ✅ Mensagens alcançam todos os usuários
- ✅ Bot recebe e responde automaticamente

### Teste 3: Mensagens Privadas
- ✅ Apenas destinatário recebe a mensagem
- ✅ Servidor registra mensagem privada
- ✅ Bots não recebem mensagens privadas

### Teste 4: Mudança de Apelido
- ✅ Apelido é atualizado no servidor
- ✅ Todos são notificados da mudança

### Teste 5: Desconexão
- ✅ Cliente desconecta graciosamente
- ✅ Recursos são liberados corretamente
- ✅ Outros usuários são notificados

## 🔒 Segurança e Boas Práticas

- ✅ Uso de `sync.Mutex` para evitar race conditions
- ✅ Defer para garantir fechamento de conexões
- ✅ Tratamento de erros em todas operações de I/O
- ✅ Canais para comunicação segura entre goroutines
- ✅ Validação de entrada do usuário

## 📚 Referências

Projeto baseado no código original:
- [senac-paradigmas/corrotinas-go](https://github.com/celsocrivelaro/senac-paradigmas/tree/main/corrotinas-go)

## 👨‍💻 Autor

Kayke Ahrens e Bruna Kinjo - Trabalho de Paradigmas de Programação

## 📄 Licença

Este projeto é de uso educacional.

---

## 🎯 Conclusão

Este projeto demonstra com sucesso a implementação de um sistema de chat completo em Go, utilizando conceitos avançados de programação concorrente como goroutines, canais e sincronização. Todos os requisitos foram implementados e testados com sucesso, como evidenciado nas capturas de tela acima.

**Status do Projeto**: ✅ Completo e Funcional
