# Gin Project Manager (Backend)

A lightweight RESTful API built with Go and the Gin framework for managing projects. This backend serves as the core logic for the Project Manager application, handling data persistence with SQLite.

## 🚀 Technologies

*   **Language**: Go (Golang)
*   **Framework**: [Gin Web Framework](https://github.com/gin-gonic/gin)
*   **Database**: SQLite3
*   **Driver**: go-sqlite3

## 📂 Project Structure

```text
.
├── api.sh          # Helper script for testing API endpoints
├── db.go           # Database initialization and connection logic
├── handlers.go     # HTTP route handlers (Controller logic)
├── main.go         # Application entry point and router setup
├── models.go       # Data structures (Project struct)
├── projects.db     # SQLite database file (auto-generated)
└── frontend/       # Frontend application files
```

## 🛠️ Setup & Installation

1.  **Prerequisites**: Ensure you have Go installed on your system.
2.  **Clone/Nav**: Navigate to the project directory.
3.  **Install Dependencies**:
    ```bash
    go mod tidy
    ```
4.  **Run the Server**:
    ```bash
    go run .
    ```
    The server will start on `http://localhost:8080`.

## 📡 API Endpoints

### 1. Create Project
Add a new project to the database.
- **URL**: `/projects`
- **Method**: `POST`
- **Body**:
  ```json
  {
    "title": "My New Project"
  }
  ```
- **Response**: `201 Created`

### 2. Search / List Projects
Retrieve all projects or search by title.
- **URL**: `/projects`
- **Method**: `GET`
- **Query Params**:
  - `title` (optional): Filter projects by title (partial match).
  - Example: `/projects?title=feature`
- **Response**: `200 OK` (Array of projects)

### 3. Get Project Details
Fetch a specific project by its ID.
- **URL**: `/projects/:id`
- **Method**: `GET`
- **Response**: `200 OK` or `404 Not Found`

### 4. Update Project
Modify an existing project's title.
- **URL**: `/projects/:id`
- **Method**: `PUT`
- **Body**:
  ```json
  {
    "title": "Updated Title"
  }
  ```
- **Response**: `200 OK`

### 5. Delete Project
Remove a project from the database.
- **URL**: `/projects/:id`
- **Method**: `DELETE`
- **Response**: `200 OK` or `404 Not Found`

## 🖥️ Testing with Terminal (api.sh)

A convenience script `api.sh` is provided to test endpoints without writing long `curl` commands manually. It is robust and uses `jq` if available for pretty-printed output.

**Usage:**
```bash
chmod +x api.sh
./api.sh [COMMAND] [ARGS...]
```

**Examples:**
```bash
./api.sh create "Backend Refactor"
./api.sh list
./api.sh list "Refactor"
./api.sh get 1
./api.sh update 1 "API Refactor"
./api.sh delete 1
```

## 💾 Database Schema

The application uses a local SQLite database `projects.db`.
**Table: `projects`**
| Column | Type | Description |
|--------|------|-------------|
| id | INTEGER | Primary Key, Auto Increment |
| title | TEXT | Project Name |
