package main

type Project struct {
	ID    int    `json:"id"`
	Title string `json:"title" binding:"required"`
}
