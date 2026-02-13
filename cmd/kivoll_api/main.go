//	@title			kivoll api
//	@description	public API for kivoll.
//	@contact.name	ignytex-labs
//	@host			localhost:8080

package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/IgnyteX-Labs/kivoll_api/internal/app"
)

var (
	Version   = "dev"
	Commit    = "none"
	BuildDate = "unknown"
)

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	cfg, err := app.LoadConfig(Version, Commit, BuildDate)
	if err != nil {
		log.Fatal(err)
	}

	featureCfg, err := app.LoadFeatureConfig()
	if err != nil {
		log.Fatal(err)
	}

	appInstance, err := app.New(ctx, cfg, featureCfg)
	if err != nil {
		log.Fatal(err)
	}

	server := &http.Server{
		Addr:    cfg.HTTPAddr,
		Handler: appInstance.Router,
	}

	go func() {
		log.Printf("listening on %s", cfg.HTTPAddr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatal(err)
	}
}
