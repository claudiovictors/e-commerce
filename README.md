# VESTRA — E-commerce

Loja virtual de moda masculina essencial com painel administrativo completo.

## Stack

- **Backend:** Go + Fiber v3
- **Database:** PostgreSQL (pgx v5)
- **Templates:** gofiber/template/html
- **Frontend:** HTML/CSS vanilla + Chart.js (admin)
- **Auth:** bcrypt + sessions

## Funcionalidades

### Loja
- Catálogo de produtos com filtros por categoria, tamanho, preço e pesquisa
- Páginas de produto com imagens e variantes (tamanho/cor)
- Carrinho de compras com sessão
- Checkout com pagamento (Multicaixa Express, Wise, pagamento na entrega)
- Conta do cliente com histórico de pedidos
- Newsletter

### Admin (`/admin`)
- Dashboard com gráficos de vendas (Chart.js) e pedidos por estado
- Gestão de produtos (CRUD, imagens, variantes, destaque)
- Gestão de categorias (CRUD)
- Gestão de pedidos com filtros por estado e confirmação de pagamento
- Lista de clientes
- Controle de estoque baixo
- Newsletter (contagem de subscritores)
- Pesquisa e paginação em todas as tabelas

## Como correr

```bash
# Instalar dependências
go mod download

# Configurar banco de dados
cp .env.example .env
# Editar .env com as credenciais do PostgreSQL

# Correr
go run .
```

A aplicação inicia em `http://localhost:8080` e o admin em `http://localhost:8080/admin`.

## Variáveis de ambiente

Ver `.env.example` para todas as variáveis disponíveis.

| Variável | Default | Descrição |
|---|---|---|
| `APP_PORT` | `8080` | Porta do servidor |
| `DB_HOST` | `localhost` | Host do PostgreSQL |
| `DB_PORT` | `5432` | Porta do PostgreSQL |
| `DB_USER` | `vestra` | Utilizador do PostgreSQL |
| `DB_NAME` | `vestra` | Nome da base de dados |
| `STORE_NAME` | `VESTRA` | Nome da loja |
| `CURRENCY` | `Kz` | Moeda |
| `LOW_STOCK_THRESHOLD` | `10` | Limite de estoque baixo |
