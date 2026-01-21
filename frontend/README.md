# Frontend for Gin Project Manager

This is a modern, responsive frontend for the Gin Project Manager API.

## How to Run

1. **Start the Backend** (in the root directory):
   ```bash
   go run main.go
   ```
   *Ensures the API is running at localhost:8080*

2. **Start the Frontend** (in this directory):
   ```bash
   cd frontend
   go run main.go
   ```
   *Starts the frontend server at localhost:3000*

3. **Open Browser**:
   Visit [http://localhost:3000](http://localhost:3000)

## Features
- Create new projects
- Search for projects by ID
- Update project titles
- Delete projects
- Proxies API requests to avoid CORS issues
