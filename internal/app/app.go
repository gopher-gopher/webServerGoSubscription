package app

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"webServerGoSubscription/internal/config"
	"webServerGoSubscription/internal/http_server"
)

func Run() {
	cfg, err := config.New()
	if err != nil {
		log.Fatal(err)
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	ctx, cancel := context.WithCancel(context.Background())

	wg := &sync.WaitGroup{}
	wg.Add(2)

	go func() {
		defer wg.Done()
		if err := http_server.StartHttpServer(ctx, cfg); err != nil {
			fmt.Printf("❌ HealthServer error: %s\n", err)
		}
	}()

	go func() {
		defer wg.Done()
		<-quit
		cancel()
		close(quit)
	}()

	wg.Wait()
}
