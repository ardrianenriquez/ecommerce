

## Database

https://dbdiagram.io/d/Ecommerce-Go-693a1ac0e877c630745d8dc3

users:
  id, email, password_hash, role (customer, admin), timestamps

shops:
  id, name, description, status (open, close, suspended), timestamps

products:
  id, shop_id, name, description, sku, price_in_cents,
  max_order_quantity, stock_quantity, status, timestamps

carts:
  id, user_id, status (active, checked_out), expires_at, timestamps

cart_items:
  id, cart_id, product_id, quantity,
  unit_price_in_cents, total_price_in_cents, timestamps

orders:
  id, user_id, total_in_cents, status (pending_payment, paid, cancelled),
  payment_reference, timestamps

ordered_items:
  id, order_id, product_id (nullable),
  name, sku,
  quantity, unit_price_in_cents, total_price_in_cents,
  timestamps


users.email → unique index
carts.user_id, status → for active cart lookup
products.shop_id → for product listing per shop
orders.user_id

## Migration
https://betterstack.com/community/guides/scaling-go/golang-migrate/
https://github.com/golang-migrate/migrate/blob/v4.19.1/database/postgres/TUTORIAL.md

golang-migrate
- CLI for doing migration like rails g migration

curl -L https://github.com/golang-migrate/migrate/releases/latest/download/migrate.linux-amd64.tar.gz | tar xz
sudo mv migrate /usr/local/bin/

## Libraries
# Tidy and check
go mod tidy
go mod download

# Core web framework
go get github.com/gin-gonic/gin

# Database
go get github.com/lib/pq
go get github.com/golang-migrate/migrate/v4
go get github.com/golang-migrate/migrate/v4/database/postgres
go get github.com/golang-migrate/migrate/v4/source/file

# Config / Env
go get github.com/joho/godotenv

# Redis
go get github.com/redis/go-redis/v9

# Auth (JWT)
go get github.com/golang-jwt/jwt/v5
go get golang.org/x/crypto/bcrypt

# Testing (add these for later)
go get github.com/stretchr/testify/assert
go get github.com/stretchr/testify/mock
go get github.com/testcontainers/testcontainers-go
go get github.com/testcontainers/testcontainers-go/modules/postgres
go get github.com/testcontainers/testcontainers-go/wait
