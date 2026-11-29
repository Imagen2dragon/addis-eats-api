package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Imagen2dragon/addis-eats-api/internal/menu"
)

type application struct {
	logger *log.Logger
	dishes menu.DishReader
}

func main() {
	addr := os.Getenv("API_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	app := &application{
		logger: log.New(os.Stdout, "", log.LstdFlags),
		dishes: menu.NewMemoryStore(),
	}

	srv := &http.Server{
		Addr:         addr,
		Handler:      app.routes(),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  time.Minute,
	}

	app.logger.Printf("listening on %s", addr)
	app.logger.Fatal(srv.ListenAndServe())
}
