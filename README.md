# 🚀 E-Commerce Backend Microservices

A modern, high-performance, and scalable E-Commerce backend API built with Go (Golang). This project demonstrates a microservices architecture pattern using PostgreSQL for persistence, Redis for caching, and Elasticsearch for advanced search capabilities.

## 🛠 Tech Stack

- **Golang**: High-performance backend API.
- **PostgreSQL**: Relational database for persistent data storage.
- **Redis**: In-memory data structure store used for caching to reduce database load.
- **Elasticsearch**: Search engine for full-text and fuzzy search capabilities.
- **Docker & Docker Compose**: Containerization and orchestration for easy setup.

## 🔥 Key Features

- **Product Management**: Create and list products with persistent storage.
- **Polyglot Persistence**: Data is automatically synchronized across PostgreSQL, Redis, and Elasticsearch upon creation.
- **Smart Caching**: Implements a cache-aside pattern. Reads check Redis first; if a cache miss occurs, data is fetched from DB and cached.
- **Advanced Search**: Utilizes Elasticsearch for fuzzy search (e.g., searching "samsun" finds "Samsung").
- **Auto-Invalidation**: Automatically clears Redis cache when a new product is added to ensure data consistency.

## 🚀 Getting Started

### Prerequisites
- Docker Desktop (installed and running)
- Go (1.20 or higher)

### Installation

1. **Clone the repository**
   ```bash
   git clone https://github.com/kuzey4141/ecommerce-microservices-go.git
   cd ecommerce-microservices-go