# 📚 Go Native API

![Go Version](https://img.shields.io/badge/Go-1.22+-blue?logo=go)
![License](https://img.shields.io/badge/License-MIT-green.svg)
![Swagger](https://img.shields.io/badge/Docs-Swagger-orange?logo=swagger)
![Database](https://img.shields.io/badge/DB-MySQL-blue?logo=mysql)

A simple RESTful API built with **Golang**, **Gorilla Mux**, and **GORM**.  
This project demonstrates clean structuring with **DTO (Data Transfer Object)**, request/response helpers, and **Swagger** documentation.

---

## 🚀 Features
- CRUD API for:
  - **Authors**
  - **Books**
- UUID as primary key & foreign key
- DTO pattern for request/response validation
- Centralized response formatter (`helper.Response`)
- Swagger API documentation
- MySQL support (via GORM)

---

## 📂 Project Structure

````

go-native-api/
├── src/
│   ├── config/        # Database & environment configuration
│   ├── controllers/   # Route handlers (Author, Book, etc.)
│   ├── dto/           # Data Transfer Objects
│   ├── helper/        # Response formatter, utilities
│   ├── models/        # GORM models (Author, Book, etc.)
│   ├── routes/        # API route definitions
│   └── main.go        # Application entrypoint
└── README.md

````

---

## 🛠️ Installation & Setup

### 1. Clone Repository
```bash
git clone https://github.com/username/go-native-api.git
cd go-native-api
````

### 2. Install Dependencies

```bash
go mod tidy
```

### 3. Setup Environment Variables

Create `.env` file:

```env
APP_PORT=8080
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASS=password
DB_NAME=go_native_api
```

### 4. Run Database Migration

Models will be auto-migrated on app start.

### 5. Run the Server

```bash
go run src/main.go
```

Server will be available at:

```
http://localhost:8080
```

---

## 📖 API Documentation (Swagger)

Swagger is integrated with the project.
Generate swagger docs:

```bash
swag init -g src/main.go
```

Swagger UI available at:

```
http://localhost:8080/swagger/index.html
```

---

## 📌 Example Endpoints

### Get All Authors

```http
GET /api/authors
```

### Create Author

```http
POST /api/authors
Content-Type: application/json

{
  "name": "John Doe",
  "email": "john@example.com"
}
```

### Get All Books

```http
GET /api/books
```

### Create Book

```http
POST /api/books
Content-Type: application/json

{
  "title": "New Book",
  "description": "Some description",
  "author_id": "uuid-here"
}
```

---

## 🧩 Tech Stack

* **Golang**
* **Gorilla Mux** (router)
* **GORM** (ORM)
* **MySQL**
* **Swagger** (API docs)
* **UUID** (Primary Key)

---

## 🤝 Contributing

Pull requests are welcome.
For major changes, please open an issue first to discuss what you would like to change.

---

## 📄 License

This project is licensed under the [MIT License](LICENSE).

