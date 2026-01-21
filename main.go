package main

import "github.com/gin-gonic/gin"

func main() {
	database := InitDB()
	defer database.Close()

	env := &Env{db: database}

	r := gin.Default()
	r.POST("/projects", env.CreateProject)
	r.GET("/projects/:id", env.GetProject)
	r.GET("/projects", env.SearchProject)
	r.PUT("/projects/:id", env.UpdateProject)
	r.DELETE("/projects/:id", env.DeleteProject)
	r.Run(":8080")
}
