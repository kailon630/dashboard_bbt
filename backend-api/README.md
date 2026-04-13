# Dashboard API - Backend Golang

Backend API para Dashboard de Viagens SaaS multi-cliente.

## 🚀 Stack

- **Golang** 1.21+
- **Gin** (web framework)
- **GORM** (ORM)
- **PostgreSQL** (database)
- **Redis** (cache)
- **JWT** (autenticação)

## 📁 Estrutura

```
backend-api/
├── cmd/api/              # Entry point
├── internal/             # Código privado
│   ├── config/          # Configurações
│   ├── middleware/      # Middlewares HTTP
│   ├── handlers/        # HTTP handlers
│   ├── services/        # Lógica de negócio
│   ├── repositories/    # Data access
│   ├── models/          # Estruturas de dados
│   ├── utils/           # Utilitários
│   └── database/        # Conexões DB
├── pkg/                 # Código público
│   └── wintour/        # Cliente Wintour API
├── migrations/          # SQL migrations
└── tests/              # Testes
```

## ⚙️ Setup

### 1. Instalar dependências

```bash
make install
```

### 2. Configurar ambiente

```bash
cp .env.example .env
# Editar .env com suas credenciais
```

### 3. Rodar aplicação

```bash
make run
```

### 4. Build

```bash
make build
./dashboard-api
```

## 🧪 Testes

```bash
make test
```

## 📝 Migrations

```bash
make migrate
```

## 🐳 Docker (Dev)

```bash
make docker-up    # Sobe PostgreSQL + Redis
make docker-down  # Para containers
make docker-logs  # Ver logs
```

## 📚 Próximos Passos

1. Implementar autenticação JWT completa
2. Implementar cliente Wintour
3. Implementar cache Redis
4. Adicionar testes
5. Deploy em VPS

## 🔗 Links

- Documentação: Ver `/docs`
- API Endpoints: `GET /health`

---

**Versão:** 1.0.0  
**Criado:** 26/12/2024
