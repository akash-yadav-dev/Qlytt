package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/qlytt/qlytt/internal/api"
	"github.com/qlytt/qlytt/internal/auth"
	"github.com/qlytt/qlytt/internal/config"
	"github.com/qlytt/qlytt/internal/metrics"
	"github.com/qlytt/qlytt/internal/queue"
	"github.com/qlytt/qlytt/internal/scheduler"
	"github.com/qlytt/qlytt/internal/storage/sqlite"
	"github.com/qlytt/qlytt/internal/webui"
	"github.com/qlytt/qlytt/internal/worker"
)

func Run(ctx context.Context, cfg config.Config, log *slog.Logger) error {
	cfg.UIEnabled = cfg.UIEnabled && webui.Enabled()
	store, err := sqlite.Open(cfg.DatabasePath)
	if err != nil {
		return err
	}
	defer store.Close()

	queueService := queue.NewService(store, cfg.LeaseDuration, cfg.RetryBase, cfg.RetryMax)
	var admin *auth.AdminService
	if cfg.UIEnabled {
		admin = auth.NewAdminService(store.DB(), cfg.PublicURL, cfg.SessionTTL, cfg.SetupTokenTTL)
		if token, created, err := admin.EnsureSetupToken(ctx); err != nil {
			return err
		} else if created {
			log.Warn("qlytt web console requires setup", "url", cfg.PublicURL+"/admin/setup", "setup_token", token)
		}
	}
	m := &metrics.Metrics{}
	workers := worker.NewHub(queueService, m, cfg.LeaseDuration, cfg.MaxResultBytes, log)
	sched := scheduler.New(queueService, cfg.SchedulerEvery, cfg.RetentionEvery, cfg.SuccessRetention, cfg.FailureRetention, m, log)
	apiHandler := api.New(queueService, workers, m, cfg.MaxPayloadBytes, cfg.Token, admin, cfg)
	handler := http.Handler(apiHandler)
	if cfg.UIEnabled && webui.Enabled() {
		mux := http.NewServeMux()
		mux.Handle("/", apiHandler)
		mux.HandleFunc("GET /admin", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/admin/", http.StatusTemporaryRedirect)
		})
		mux.Handle("GET /admin/", http.StripPrefix("/admin/", webui.Handler()))
		handler = mux
	}
	server := &http.Server{
		Addr: cfg.Addr, Handler: handler,
		ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 75 * time.Second,
	}

	runCtx, cancel := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer cancel()
	go sched.Run(runCtx)
	go workers.Run(runCtx)
	go func() {
		<-runCtx.Done()
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer shutdownCancel()
		_ = server.Shutdown(shutdownCtx)
	}()

	log.Info("qlytt server started", "addr", cfg.Addr, "database", cfg.DatabasePath)
	err = server.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
