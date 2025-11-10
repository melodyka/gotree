package main

import (
	"net/http"
	"ping"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.LoadHTMLGlob("templates/*")

	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{})
	})

	r.POST("/submit", func(c *gin.Context) {
		name := c.PostForm("name")
		//message := c.PostForm("message")
		res := ping.Index_ping(name)
		c.HTML(http.StatusOK, "index.html", gin.H{
			"name":    name,
			"message": res,
		})
	})

	r.Run(":8080")
}
