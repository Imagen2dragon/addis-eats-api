package main

import (
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/Imagen2dragon/addis-eats-api/internal/menu"
	"github.com/Imagen2dragon/addis-eats-api/internal/order"
)

type config struct {
	addr    string
	origins []string
}

type application struct {
	config config
	logger *log.Logger
	dishes menu.DishReader
	orders order.Store
}

func loadConfig() config {
	addr := os.Getenv("API_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	rawOrigins := os.Getenv("CORS_ORIGINS")
	if rawOrigins == "" {
		rawOrigins = "http://localhost:3000"
	}
	var origins []string
	for _, o := range strings.Split(rawOrigins, ",") {
		if trimmed := strings.TrimSpace(o); trimmed != "" {
			origins = append(origins, trimmed)
		}
	}

	return config{
		addr:    addr,
		origins: origins,
	}
}

func main() {
	cfg := loadConfig()

	app := &application{
		config: cfg,
		logger: log.New(os.Stdout, "", log.LstdFlags),
		dishes: menu.NewMemoryStore(),
		orders: order.NewMemoryStore(),
	}

	srv := &http.Server{
		Addr:         cfg.addr,
		Handler:      app.routes(),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  time.Minute,
	}

	app.logger.Printf("listening on %s", cfg.addr)
	app.logger.Fatal(srv.ListenAndServe())
}
