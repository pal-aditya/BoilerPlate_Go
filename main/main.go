package main

import (
	"context"
	"flag"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	Configload "github.com/pal-aditya/boiler-plate/ConfigLoad"
	student "github.com/pal-aditya/boiler-plate/Student"
)

func main() {
	// Config Loading
	cfg := Configload.Mustload()
	configpath := os.Getenv("CONFIG_PATH")
	if configpath == "" {
		flags := flag.String("config", "", "Path to Config")
		flag.Parse()
		configpath = *flags
		if configpath == "" {
			log.Fatal("Invalid Config path")
		}
	}
	if _, err := os.Stat(configpath); os.IsNotExist(err) {
		log.Fatal("File does not exist", err.Error())
	}

	// Http Server creation
	router := http.NewServeMux()
	server := http.Server{
		Addr:    cfg.Addr,
		Handler: router,
	}
	// Graceful shutdown
	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGABRT, syscall.SIGTERM, syscall.SIGABRT)
	go func() {
		err := server.ListenAndServe()
		if err != nil {
			log.Fatal("Error Coud not start server:", err.Error())
			return
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	slog.Info("Shutting down the server")
	err := server.Shutdown(ctx)
	if err != nil {
		log.Fatal("Server cannot be shutdown:", err.Error())
	}
	slog.Info("Server shutdown sucessfully")

	// Creating Handlerfunc
	router.HandleFunc("GET /", student.Getrequest)
}
