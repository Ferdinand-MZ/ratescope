package main

import (
	"context"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	spkdeposito "spk-deposito"
	"spk-deposito/internal/config"
	"spk-deposito/internal/handler"
	"spk-deposito/internal/repository"
	"spk-deposito/internal/service"
)

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	pool, err := repository.NewPool(ctx, cfg.DatabaseURL)
	cancel()
	if err != nil {
		log.Fatalf("Gagal terhubung ke PostgreSQL: %v", err)
	}
	defer pool.Close()

	if cfg.AutoMigrate {
		migCtx, migCancel := context.WithTimeout(context.Background(), 30*time.Second)
		if err := repository.RunSQLFiles(migCtx, pool, spkdeposito.MigrationsFS, "migrations", "001_"); err != nil {
			migCancel()
			log.Fatalf("Gagal menjalankan migrasi skema: %v", err)
		}
		migCancel()
	}

	userRepo := repository.NewUserRepository(pool)
	altRepo := repository.NewAlternatifRepository(pool)
	kritRepo := repository.NewKriteriaRepository(pool)
	nilaiRepo := repository.NewNilaiRepository(pool)
	evalRepo := repository.NewEvaluasiRepository(pool)
	simRepo := repository.NewSimulasiRepository(pool)
	auditRepo := repository.NewAuditRepository(pool)

	if cfg.AutoSeed {
		seedCtx, seedCancel := context.WithTimeout(context.Background(), 30*time.Second)
		if err := repository.RunSQLFiles(seedCtx, pool, spkdeposito.MigrationsFS, "migrations", "002_"); err != nil {
			seedCancel()
			log.Fatalf("Gagal menjalankan seed data SQL: %v", err)
		}
		if err := userRepo.SeedDefaultUsers(seedCtx, service.HashPassword); err != nil {
			seedCancel()
			log.Fatalf("Gagal melakukan seed akun default: %v", err)
		}
		seedCancel()
	}

	sessions := service.NewSessionStore()
	loginLimiter := service.NewLoginRateLimiter()
	regLimiter := service.NewLoginRateLimiter()
	sawEngine := service.NewSawEngine()
	exportSvc := service.NewExportService()
	auditSvc := service.NewAuditService(auditRepo)

	authH := handler.NewAuthHandler(pool, userRepo, sessions, loginLimiter, regLimiter, auditSvc, cfg.CookieSecure)
	masterH := handler.NewMasterHandler(pool, altRepo, kritRepo, nilaiRepo, auditSvc)
	sawH := handler.NewSAWHandler(pool, altRepo, kritRepo, nilaiRepo, evalRepo, simRepo, auditRepo, sawEngine, exportSvc, auditSvc)

	distFS, err := fs.Sub(spkdeposito.WebDistFS, "web/dist")
	if err != nil {
		log.Fatalf("Gagal memuat aset frontend tersemat: %v", err)
	}

	router := handler.NewRouter(authH, masterH, sawH, sessions, distFS)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		log.Printf("RateScope (SPK Deposito SAW) berjalan pada http://localhost:%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Server berhenti tak terduga: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("Shutdown paksa: %v", err)
	}
	log.Println("Server RateScope berhasil dihentikan.")
}
