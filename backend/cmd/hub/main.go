package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ieee-iff-campos/hub/internal/auth"
	"github.com/ieee-iff-campos/hub/internal/config"
	"github.com/ieee-iff-campos/hub/internal/server"
	"github.com/ieee-iff-campos/hub/internal/store"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("configuração inválida: %v", err)
	}

	st, err := store.Open(cfg)
	if err != nil {
		log.Fatalf("falha ao inicializar banco SQLite: %v", err)
	}
	defer func() { _ = st.Close() }()

	authenticator := auth.NewLDAPAuthenticator(cfg)
	router := server.NewRouter(cfg, st, authenticator)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("HUB IEEE IFF Campos Centro ouvindo em :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("erro no servidor HTTP: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("encerramento forçado: %v", err)
	}
}
