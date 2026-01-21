package main

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Env struct {
	db *sql.DB
}

func (e *Env) handleError(c *gin.Context, err error, httpCode int, errStr string) bool {
	if err != nil {
		c.JSON(httpCode, gin.H{"error": errStr})
		return true
	}
	return false
}

func (e *Env) CreateProject(c *gin.Context) {
	var p Project
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Title is required"})
		return
	}

	_, err := e.db.Exec("INSERT INTO projects (title) VALUES (?)", p.Title)
	if e.handleError(c, err, http.StatusInternalServerError, "Database insert error") {
		return
	}

	c.JSON(http.StatusCreated, gin.H{"status": "Project Saved!"})
}

func (e *Env) GetProject(c *gin.Context) {
	id := c.Param("id")
	var p Project

	err := e.db.QueryRow("SELECT id, title FROM projects WHERE id=?", id).Scan(&p.ID, &p.Title)
	if e.handleError(c, err, http.StatusNotFound, "Project not found") {
		return
	}

	c.JSON(http.StatusOK, p)
}

func (e *Env) SearchProject(c *gin.Context) {
	search := c.Query("title")

	var rows *sql.Rows
	var err error
	if search != "" {
		rows, err = e.db.Query("SELECT id, title FROM projects WHERE title LIKE ?", "%"+search+"%")
	} else {
		rows, err = e.db.Query("SELECT id, title FROM projects")
	}

	if e.handleError(c, err, http.StatusInternalServerError, "Database query error") {
		return
	}
	defer rows.Close()

	var projects []Project
	for rows.Next() {
		var p Project
		if err := rows.Scan(&p.ID, &p.Title); err != nil {
			continue
		}
		projects = append(projects, p)
	}

	c.JSON(http.StatusOK, projects)
}

func (e *Env) UpdateProject(c *gin.Context) {
	id := c.Param("id")
	var p Project

	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	_, err := e.db.Exec("UPDATE projects SET title = ? WHERE id = ?", p.Title, id)
	if e.handleError(c, err, http.StatusInternalServerError, "Database update error") {
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "Project Title Updated!!"})
}

func (e *Env) DeleteProject(c *gin.Context) {
	id := c.Param("id")

	results, err := e.db.Exec("DELETE FROM projects WHERE id = ?", id)
	if e.handleError(c, err, http.StatusInternalServerError, "Error deleting project") {
		return
	}

	rowsAffected, _ := results.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "No project exists with this id"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "Project deleted"})
}
