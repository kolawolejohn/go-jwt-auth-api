package main

import (
	"context"
	"go_auth/internal/app"
	httpserver "go_auth/internal/http"
	"log"
	"net/http"
	"time"
)

func main() {

	ctx := context.Background()

	a, err := app.New(ctx)

	if err != nil {
		log.Fatalf("Startup failed : %v", err)
	}

	defer func() {
		if err := a.Close(ctx); err != nil {
			log.Printf("Shutdown warning: %v", err)
		}
	}()

	router := httpserver.NewRouter(a)

	srv := &http.Server{
		Addr:              ":" + a.Config.ServerPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("Server Running on %s", srv.Addr)

	if err := srv.ListenAndServe(); err != nil {
		if err == http.ErrServerClosed {
			log.Printf("Server closed")
			return
		}
		log.Fatalf("Server error %v", err)
	}
}
