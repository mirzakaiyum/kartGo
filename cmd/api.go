package main

import (
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// mount
func (app *application) mount() http.Handler {
	r := chi.NewRouter()

	// A good base middleware stack
  r.Use(middleware.RequestID) // Rate limiting
  r.Use(middleware.RealIP) // Rate limiting and analytics
  r.Use(middleware.Logger)
  r.Use(middleware.Recoverer)

  // Set a timeout value on the request context (ctx), that will signal
  // through ctx.Done() that the request has timed out and further
  // processing should be stopped.
  r.Use(middleware.Timeout(60 * time.Second))

  r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("things working"))
  })
	// http.ListenAndServe(":3000", r)
	return r
}

// run
func (app *application) run(h http.Handler) error {
	srv := &http.Server{
		Addr: app.config.addr,
		Handler: h,
		WriteTimeout: time.Second * 30, // Optional
		ReadTimeout: time.Second * 10,
		IdleTimeout: time.Minute,
}
log.Printf("Server has started at addr %s", app.config.addr)
return  srv.ListenAndServe()
}

// This file is for the API server. It will contain the code to start the server and handle requests.
type application struct {
	config config
	// logger
	// db driver
}

// This struct will hold the configuration for the application. It can be used to store things like database connection strings, API keys, etc.
type config struct {
	addr string   // The address the server will listen on, e.g. ":4000"
	db   dbConfig // The database configuration
}

type dbConfig struct {
	dsn string // username, password
}
