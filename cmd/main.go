package main

import (
	"auth-service/config"
	"auth-service/handler"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	_, err := config.LoadConfig()

	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(gin.Logger())

	handler.SetupRouter(r)

	log.Println("app run")
	r.Run()
}
