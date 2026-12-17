package main

import (
	"context"
	"log"
	"net"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/ktsoator/pigeon/internal/httpapi"
	"github.com/ktsoator/pigeon/internal/repository"
	"github.com/ktsoator/pigeon/internal/startup"
)

func main() {
	_, db, closeDB, err := startup.OpenPostgres(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	defer closeDB()
	log.Print("Connected to PostgreSQL")

	router := initWebServer(db)
	listener, err := net.Listen("tcp", "127.0.0.1:8109")
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("API listening on http://%s", listener.Addr())
	if err := router.RunListener(listener); err != nil {
		log.Fatal(err)
	}
}

func initWebServer(db *gorm.DB) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger())

	msgRoutes := router.Group("/msg")

	templateRepo := repository.NewTemplateRepository(db)
	templateHandler := httpapi.NewTemplateHandler(templateRepo)
	templateHandler.RegisterRouter(msgRoutes.Group("/templates"))

	messageRepo := repository.NewMessageRepository(db)
	messageHandler := httpapi.NewMessageHandler(messageRepo)
	messageHandler.RegisterRouter(msgRoutes.Group("/messages"))

	return router
}
