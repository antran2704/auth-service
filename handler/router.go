package handler

import "github.com/gin-gonic/gin"

func SetupRouter(r *gin.Engine) {
	r.Use(gin.Recovery())
	r.Use(gin.Logger())

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})
}
