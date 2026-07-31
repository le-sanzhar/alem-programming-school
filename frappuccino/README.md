# Frappuccino

**Frappuccino** is an educational backend project simulating a coffee shop management system. It’s written in Go and uses PostgreSQL for data persistence, running inside Docker containers.

## Features

- Inventory management (ingredients, quantity, unit price)
- Menu management (name, description, price, ingredients)
- Order creation and processing
- Order status tracking and price history
- RESTful API with CRUD operations
- PostgreSQL for structured storage

## Tech Stack

- RESTful API w Go
- Here’s a clea PostgreSQL
-a clean and conc Docker & Docker Compose
-oncise README.md  JSON

## Getting Started

1. Clone the repository:
   ```bash
   git clone https://github.com/your-username/frappuccino.git
   cd frappuccino

 2. Run the app with Docker:

docker-compose up --build


 3. API will be available at:

http://localhost:8080



Endpoints Overview
 • POST /inventory, GET /inventory, GET /inventory/{id}, etc.
 • POST /menu, GET /menu, GET /menu/{id}, etc.
 • POST /orders, GET /orders/{id}, etc.
 • GET /reports/total-sales, GET /reports/popular-items
