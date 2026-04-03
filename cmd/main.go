package main

import (
	"log"
	"log/slog"
	"os"
)

func main() {
	cfg := config{
		addr: ":8000",
		db:   dbConfig{},
	}
	api := &application{
		config: cfg,
	}
	//logger
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)


	if err := api.run(api.mount()); err != nil {
		slog.Error("Server has failed to start, Error: %s", err)
		os.Exit(1)
	}
}