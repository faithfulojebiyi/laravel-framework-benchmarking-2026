package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"chirper-gin/internal/database"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

func main() {
	dsn, err := database.MySQLDSN(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()

	if len(os.Args) > 1 {
		if os.Args[1] != "migrate" {
			log.Fatalf("unknown command %q: run with no arguments to serve, or migrate [--force]", os.Args[1])
		}
		if err := migrate(db); err != nil {
			log.Fatalf("migrate: %v", err)
		}
		return
	}

	maxConnections := 10
	if v := os.Getenv("DB_MAX_CONNECTIONS"); v != "" {
		if maxConnections, err = strconv.Atoi(v); err != nil || maxConnections < 1 {
			log.Fatal("DB_MAX_CONNECTIONS must be a positive integer")
		}
	}
	db.SetMaxOpenConns(maxConnections)
	db.SetMaxIdleConns(maxConnections)
	db.SetConnMaxLifetime(3 * time.Minute)
	pingCtx, cancelPing := context.WithTimeout(context.Background(), 10*time.Second)
	if err := db.PingContext(pingCtx); err != nil {
		log.Fatalf("connect to database: %v", err)
	}
	cancelPing()

	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())
	h := &handlers{db: db}
	router.GET("/api/v1/chirps", h.list)
	router.GET("/api/v1/chirps/:id", h.show)
	router.GET("/up", func(c *gin.Context) { c.Status(http.StatusOK) })

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	server := &http.Server{Addr: ":" + port, Handler: router, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second}
	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("listen: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = server.Shutdown(ctx)
}
