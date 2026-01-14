# GO gRPC Teste - Todo Service

Este é um projeto de teste simples para demonstrar como implementar um serviço gRPC em Go, criando um sistema básico de tarefas (Todo).

## 📁 Estrutura do Projeto

```
GO_GRPC_Teste/
├── client/
│   └── main.go          # Cliente gRPC para testar o serviço
├── server/
│   └── main.go          # Servidor gRPC com implementação do serviço
├── proto/
│   ├── todo.proto       # Definição do serviço e mensagens Protocol Buffers
│   ├── todo.pb.go       # Código Go gerado a partir do .proto
│   └── todo_grpc.pb.go  # Código gRPC Go gerado
├── go.mod
├── go.sum
└── README.md
```

## 🚀 Tecnologias Utilizadas

- **Go 1.24.3** - Linguagem de programação
- **gRPC** - Framework para comunicação entre serviços
- **Protocol Buffers (protobuf)** - Sistema de serialização de dados

## 📋 Funcionalidades

O projeto implementa um serviço básico de Todo com as seguintes operações:

- **CreateTask**: Cria uma nova tarefa com título fornecido

### Mensagens Protocol Buffers

- `Task`: Representa uma tarefa com ID, título e status de completude
- `CreateTaskRequest`: Requisição para criar uma nova tarefa
- `TaskResponse`: Resposta contendo a tarefa criada

## 🛠️ Pré-requisitos

- Go 1.24.3 ou superior
- Dependências do projeto (instaladas automaticamente com `go mod tidy`)

## 📦 Instalação

1. Clone ou baixe o projeto:
```bash
cd GO_GRPC_Teste
```

2. Instale as dependências:
```bash
go mod tidy
```

## ▶️ Como Executar

### 1. Iniciar o Servidor

Em um terminal, execute o servidor gRPC:

```bash
go run server/main.go
```

O servidor iniciará na porta `:50051` e você verá a mensagem:
```
Servidor gRPC ouvindo na porta :50051
```

### 2. Executar o Cliente

Em outro terminal (mantendo o servidor em execução), execute o cliente:

```bash
go run client/main.go
```

O cliente criará uma tarefa e você verá a resposta:
```
Tarefa criada: id:"1" title:"Minha primeira tarefa" completed:false
```

## 🔧 Regenerando os Arquivos Protocol Buffers

Se você modificar o arquivo `proto/todo.proto`, será necessário regenerar os arquivos Go:

1. Instale o compilador protoc e o plugin para Go (se ainda não tiver):
```bash
# Instalar protoc (no macOS com Homebrew)
brew install protobuf

# Instalar plugins Go
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

2. Regenere os arquivos:
```bash
protoc --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    proto/todo.proto
```

## 📖 Como Funciona

1. **Servidor (`server/main.go`)**:
   - Implementa a interface `TodoService`
   - Escuta na porta 50051
   - Processa requisições `CreateTask` e retorna uma tarefa com ID "1"

2. **Cliente (`client/main.go`)**:
   - Conecta ao servidor na porta 50051
   - Envia uma requisição para criar uma tarefa chamada "Minha primeira tarefa"
   - Exibe a resposta recebida do servidor

3. **Protocol Buffers (`proto/todo.proto`)**:
   - Define a estrutura das mensagens e serviços
   - Usado para gerar código Go automaticamente

## 📄 Licença

Este é um projeto de teste/estudo sem licença específica.
