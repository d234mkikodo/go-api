# Go API Project

Advanced REST API built with Go, featuring CRUD operations, search, pagination, and validation.

## 🚀 Features

- **CRUD Operations** - Create, Read, Update, Delete users
- **Search & Filter** - Search users by name
- **Pagination** - Efficient data pagination
- **Input Validation** - Robust data validation
- **Error Handling** - Standardized error responses
- **Logging** - Request logging middleware

## 📚 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/users` | Get all users (with search & pagination) |
| GET | `/users/:id` | Get user by ID |
| POST | `/users` | Create new user |
| PUT | `/users/:id` | Update user |
| DELETE | `/users/:id` | Delete user |

## 🔧 Search & Pagination

### Search by name:
```http
GET /users?name=john
