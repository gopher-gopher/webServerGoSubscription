package http_server

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"webServerGoSubscription/internal/database/postgresql"
	"webServerGoSubscription/internal/logger"
	"webServerGoSubscription/internal/repository"

	"time"
	"webServerGoSubscription/internal/config"

	"github.com/sirupsen/logrus"
	"github.com/swaggo/http-swagger"
	"github.com/uptrace/bun"
)

type Payload struct {
	Name   string   `json:"name"`
	Links  []string `json:"links"`
	Status int      `json:"status"`
}

type HttpServer struct {
	Server     *http.Server
	Sql        *bun.DB
	Logger     *logrus.Logger
	Repository *repository.Repository
}

func NewHttpServer(mux *http.ServeMux, cfg *config.Config) *HttpServer {
	lgr := logger.NewLogger()
	pgx, err := postgresql.NewDB(cfg, lgr)
	if err != nil {
		log.Fatal(err)
	}
	return &HttpServer{
		Server: &http.Server{
			Addr:         fmt.Sprintf(":%s", cfg.Port),
			Handler:      HttpMiddleware(lgr, mux),
			ReadTimeout:  15 * time.Second,
			WriteTimeout: 30 * time.Second,
			IdleTimeout:  60 * time.Second,
		},
		Sql:        pgx,
		Logger:     lgr,
		Repository: repository.NewRepo(pgx.DB),
	}
}

func StartHttpServer(ctx context.Context, cfg *config.Config) error {
	mux := http.NewServeMux()
	httpServer := NewHttpServer(mux, cfg)

	mux.HandleFunc("POST /add/", httpServer.Add)
	mux.HandleFunc("GET /get/", httpServer.Get)
	mux.HandleFunc("PATCH /update/", httpServer.Update)
	mux.HandleFunc("DELETE /delete/", httpServer.Delete)
	mux.HandleFunc("GET /sum/", httpServer.SumByPeriod)
	mux.HandleFunc("GET /health/", httpServer.Health)

	mux.HandleFunc("GET /swagger/", httpSwagger.Handler(
		httpSwagger.URL(fmt.Sprintf("http://localhost:%s/swagger/doc.json", cfg.Port)),
	))

	//Undocumented method get all subcription User
	mux.HandleFunc("GET /getList/", httpServer.GetList)
	go func() {
		fmt.Println("✅ Http Server Started on " + cfg.Port)
		if err := httpServer.Server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			fmt.Printf("❌ ListenAndServe error: %v\n", err)
		}
	}()

	<-ctx.Done()

	fmt.Println("🛑 Http Server Stopping...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return httpServer.Server.Shutdown(shutdownCtx)
}
