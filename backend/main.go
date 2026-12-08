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
	_ "time/tzdata" // the Docker image has no zoneinfo

	"github.com/gin-gonic/gin"

	"dokon/backend/internal/api"
	"dokon/backend/internal/auth"
	"dokon/backend/internal/config"
	"dokon/backend/internal/database"
	"dokon/backend/internal/store"
	"dokon/backend/web"
)

func main() {
	cfg := config.Load()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	tz, err := time.LoadLocation(cfg.Timezone)
	if err != nil {
		log.Fatalf("timezone %q: %v", cfg.Timezone, err)
	}

	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer pool.Close()

	if err := database.Migrate(pool); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	st := store.New(pool, tz)
	if err := st.EnsureOwner(ctx, cfg.AdminUsername, cfg.AdminPassword); err != nil {
		log.Fatalf("ensure owner: %v", err)
	}
	jwtSecret := cfg.JWTSecret
	if jwtSecret == "" {
		if jwtSecret, err = st.JWTSecret(ctx); err != nil {
			log.Fatalf("jwt secret: %v", err)
		}
	}
	if cfg.DemoData {
		if err := st.SeedDemo(ctx); err != nil {
			log.Fatalf("demo data: %v", err)
		}
	}

	go func() {
		for range time.Tick(24 * time.Hour) {
			if err := st.CleanupRefreshTokens(context.Background()); err != nil {
				log.Printf("cleanup refresh tokens: %v", err)
			}
		}
	}()

	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}
	srv := &http.Server{
		Addr: ":" + cfg.Port,
		Handler: api.NewRouter(api.Options{
			Store:       st,
			Auth:        auth.NewManager(jwtSecret),
			StaticDir:   cfg.StaticDir,
			StaticFS:    web.Dist(),
			CORSOrigins: cfg.CORSOrigins,
		}),
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      60 * time.Second,
	}

	go func() {
		var err error
		if cfg.TLSCertFile != "" && cfg.TLSKeyFile != "" {
			log.Printf("API listening on https://localhost:%s", cfg.Port)
			err = srv.ListenAndServeTLS(cfg.TLSCertFile, cfg.TLSKeyFile)
		} else {
			log.Printf("API listening on http://localhost:%s", cfg.Port)
			err = srv.ListenAndServe()
		}
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
	log.Println("server stopped")
}
