package main

import (
	"context"
	"fmt"
	"log"
	"os/signal"
	"syscall"
	"time"

	_ "golang-test-task/docs"
	"golang-test-task/internal/config"
	"golang-test-task/internal/handler"
	pgadapter "golang-test-task/internal/ports/adapters/postgres"
	"golang-test-task/internal/service"
	"golang-test-task/pkg/postgres"
	"golang-test-task/pkg/validator"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	echoSwagger "github.com/swaggo/echo-swagger"
)

// @title golang test task
// @version 1.0.0
// @description golang test task
// @BasePath /api
// @scheme http
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	err := validator.Init()
	if err != nil {
		log.Fatalf("init validator: %v", err)
	}

	cfg, err := config.New()
	if err != nil {
		log.Fatalf("init config: %v", err)
	}

	pgClient, err := postgres.New(ctx, cfg.Postgres)
	if err != nil {
		log.Fatalf("init postgres client: %v", err)
	}
	defer pgClient.Close()

	pgAdapter := pgadapter.NewPostgresAdapter(pgClient)
	svc := service.New(pgAdapter)
	hnd := handler.NewHandler(svc)

	e := echo.New()
	e.HideBanner = true

	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	e.Use(middleware.CORS())
	e.GET("swagger/*", echoSwagger.WrapHandler)

	api := e.Group("/api")
	api.POST("/num", hnd.SaveNum)

	go func() {
		log.Printf("server started on port %s", cfg.Port)
		err = e.Start(fmt.Sprintf(":%s", cfg.Port))
		if err != nil {
			log.Fatalf("server failed to start %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	log.Println("shutting down server")

	err = e.Shutdown(shutdownCtx)
	if err != nil {
		log.Fatalf("server failed to shutdown %v", err)
	}
	log.Print("server successfully stopped")
}
