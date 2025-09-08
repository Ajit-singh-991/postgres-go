# Postgres-Go Stock Management API 📈

<div align="center">

![Go Version](https://img.shields.io/badge/Go-1.16+-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Postgres](https://img.shields.io/badge/postgres-%23316192.svg?style=for-the-badge&logo=postgresql&logoColor=white)
![GORM](https://img.shields.io/badge/GORM-4.0-blue?style=for-the-badge)
[![License](https://img.shields.io/badge/license-MIT-green?style=for-the-badge)](./LICENSE)
[![Last Commit](https://img.shields.io/github/last-commit/Ajit-singh-991/postgres-go?style=for-the-badge)](https://github.com/Ajit-singh-991/postgres-go/commits/main)

<p align="center">
  <img src="docs/assets/banner.png" alt="Postgres-Go Banner" width="800px" style="border-radius: 10px; box-shadow: 0 4px 8px rgba(0,0,0,0.1);">
</p>

</div>

> A powerful and modern REST API built with Go and PostgreSQL for real-time stock management. This enterprise-grade application showcases best practices in API development, database management, and modern Go programming patterns.

<p align="center">
  <a href="#-features">Features</a> •
  <a href="#-demo">Demo</a> •
  <a href="#-installation">Installation</a> •
  <a href="#-api-reference">API Reference</a> •
  <a href="#-documentation">Documentation</a> •
  <a href="#-contributing">Contributing</a>
</p>

## ✨ Features

### Core Features
- 🚀 **RESTful API Endpoints** - Comprehensive CRUD operations for stock management
- 🔄 **Real-time Updates** - Instant stock price updates and notifications
- 🔐 **Secure Authentication** - JWT-based authentication system
- 📊 **Data Validation** - Robust input validation and error handling
- 🎯 **High Performance** - Optimized database queries and caching

### Technical Features
- 🛡️ **PostgreSQL Integration** - Robust data persistence with GORM
- 📦 **Modular Architecture** - Clean and maintainable code structure
- 🔄 **Database Migrations** - Version-controlled schema management
- 🌐 **Middleware Support** - Extensible request processing pipeline
- 📝 **OpenAPI Documentation** - Auto-generated API documentation
- 🧪 **Comprehensive Testing** - Unit and integration tests
- 🔍 **Request Logging** - Detailed activity monitoring

## 🎯 Demo

<div align="center">
  <img src="docs/assets/demo.gif" alt="Application Demo" width="600px" style="border-radius: 10px; box-shadow: 0 4px 8px rgba(0,0,0,0.1);">
</div>

### Live Demo
Try out our live demo: [Postgres-Go Demo](https://postgres-go-demo.herokuapp.com)

### API Documentation
Explore our interactive API documentation: [API Docs](https://postgres-go-demo.herokuapp.com/api-docs)

## 📋 Prerequisites

- Go 1.16 or higher
- PostgreSQL
- Git

## 🛠️ Tech Stack

<div align="center">
  <table>
    <tr>
      <td align="center" width="96">
        <img src="https://go.dev/blog/go-brand/Go-Logo/PNG/Go-Logo_Blue.png" width="48" height="48" alt="Go" />
        <br>Go
      </td>
      <td align="center" width="96">
        <img src="https://wiki.postgresql.org/images/3/30/PostgreSQL_logo.3colors.120x120.png" width="48" height="48" alt="PostgreSQL" />
        <br>PostgreSQL
      </td>
      <td align="center" width="96">
        <img src="https://gorm.io/gorm.svg" width="48" height="48" alt="GORM" />
        <br>GORM
      </td>
      <td align="center" width="96">
        <img src="https://raw.githubusercontent.com/gorilla/mux/master/docs/gorilla.png" width="48" height="48" alt="Gorilla Mux" />
        <br>Gorilla Mux
      </td>
    </tr>
  </table>
</div>

### Core Technologies
- **Go** - Fast and efficient backend development
- **PostgreSQL** - Robust and reliable database system
- **GORM** - Powerful ORM for elegant database operations
- **Gorilla Mux** - Feature-rich HTTP router

## 📁 Project Structure

```
postgres-go/
├── db/
│   ├── init.sql       # Database initialization
│   └── migrate.sql    # Database migrations
├── middleware/
│   └── handlers.go    # Request handlers
├── models/
│   └── models.go      # Data models
├── router/
│   └── router.go      # Route definitions
├── main.go           # Application entry point
├── go.mod            # Go module file
└── go.sum            # Go module checksum
```

### Key Components
- **Database (db/)**: Contains SQL scripts for database setup and migrations
- **Middleware**: Handles request processing and business logic
- **Models**: Defines data structures and database models
- **Router**: Sets up API routes and endpoints
- **Main**: Application entry point and server setup

## 🚀 Getting Started

1. **Clone the repository**
   ```bash
   git clone https://github.com/Ajit-singh-991/postgres-go.git
   cd postgres-go
   ```

2. **Set up PostgreSQL**
   - Create a new PostgreSQL database
   - Run the initialization script from `db/init.sql`
   - Run the migration script from `db/migrate.sql`

3. **Install dependencies**
   ```bash
   go mod download
   ```

4. **Run the application**
   ```bash
   go run main.go
   ```
   The server will start on [http://localhost:8080](http://localhost:8080) 🎉

## 📝 API Reference

### 🔐 Authentication
```http
POST /api/auth/register
POST /api/auth/login
POST /api/auth/refresh
```

### 📊 Stock Management

<details>
<summary>View all stock endpoints</summary>

#### Get All Stocks
```http
GET /api/stocks
```
<table>
<tr><td>Header</td><td>Type</td><td>Description</td></tr>
<tr><td>Authorization</td><td>string</td><td>JWT token</td></tr>
</table>

#### Get Single Stock
```http
GET /api/stocks/{id}
```

#### Create Stock
```http
POST /api/stocks
```
```json
{
    "name": "AAPL",
    "company": "Apple Inc.",
    "price": 150.50
}
```

#### Update Stock
```http
PUT /api/stocks/{id}
```

#### Delete Stock
```http
DELETE /api/stocks/{id}
```
</details>

### Response Examples

<details>
<summary>Successful Response</summary>

```json
{
    "status": "success",
    "data": {
        "id": 1,
        "name": "AAPL",
        "company": "Apple Inc.",
        "price": 150.50,
        "created_at": "2025-09-08T10:00:00Z",
        "updated_at": "2025-09-08T10:00:00Z"
    }
}
```
</details>

<details>
<summary>Error Response</summary>

```json
{
    "status": "error",
    "message": "Stock not found",
    "code": "NOT_FOUND",
    "timestamp": "2025-09-08T10:00:00Z"
}
```
</details>

### Status Codes

| Status Code | Description |
| :--- | :--- |
| 200 | `OK` - Request successful |
| 201 | `CREATED` - Resource created |
| 400 | `BAD REQUEST` - Invalid request |
| 401 | `UNAUTHORIZED` - Invalid authentication |
| 404 | `NOT FOUND` - Resource not found |
| 500 | `INTERNAL SERVER ERROR` - Server error |

## 🔄 Data Model

Stock Model:
```go
type Stock struct {
    ID        uint      // Unique identifier
    Name      string    // Stock name
    Company   string    // Company name
    Price     float64   // Current price
    CreatedAt time.Time // Creation timestamp
    UpdatedAt time.Time // Last update timestamp
}
```

## 🛡️ Middleware

The application includes middleware for:
- Request logging
- Error handling
- Response formatting

## 🔄 Database Migrations

Database migrations are handled through SQL scripts in the `db` directory:
- `init.sql` - Initial database setup
- `migrate.sql` - Database schema migrations

## 🤝 Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

## 📜 License

This project is licensed under the MIT License - see the LICENSE file for details.

## ✨ Author

Ajit Singh
- GitHub: [@Ajit-singh-991](https://github.com/Ajit-singh-991)
