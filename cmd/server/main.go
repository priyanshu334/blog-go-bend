package main

import (
	"net/http"

	"github.com/priyanshu334/blog-new/internal/config"
	"github.com/priyanshu334/blog-new/internal/db"
	"github.com/priyanshu334/blog-new/internal/logger"
	"github.com/priyanshu334/blog-new/internal/server"
)

func main() {
	cfg := config.Load()

	logger.Init(cfg.AppEnv)
	database, err := db.Connect(cfg.DBUrl)
	if err != nil {
		panic(err)
	}

	_ = database

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte("ok"))
	})
	srv := server.New(mux, cfg.HTTPPort)
	logger.Log.Info("server started")

	if err := srv.ListenAndServe(); err != nil {
		panic(err)
	}
}
