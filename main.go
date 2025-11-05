package main

import (
	"github.com/gin-gonic/gin"
	"io"
	"net/http"
)

func router() *gin.Engine {
	r := gin.Default()
	r.LoadHTMLGlob("web/*")

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	r.GET("/kaliningrad", func(c *gin.Context) {
		c.HTML(200, "web/kaliningrad.html", gin.H{})
	})

	r.GET("/kal", func(c *gin.Context) {
		req, _ := http.Get("http://localhost:8081/services/kaliningrad")
		defer req.Body.Close()

		body, _ := io.ReadAll(req.Body)
		c.Data(http.StatusOK, "application/json", body)
	})

	r.GET("/get_map", func(c *gin.Context) {})

	return r
}

func main() {
	r := router()

	r.Run(":8080")
}
