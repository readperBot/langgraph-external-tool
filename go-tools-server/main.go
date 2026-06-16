package main

import (
	"log"

	"go-tools-server/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.GET("/tools", handlers.ListTools)
	r.POST("/tools/:name/execute", handlers.ExecuteTool)

	log.Println("Go tools server 啟動於 :9090")
	if err := r.Run(":9090"); err != nil {
		log.Fatal(err)
	}
}
