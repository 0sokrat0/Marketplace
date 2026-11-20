package app

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/0sokrat0/marketplace/config"
	"github.com/0sokrat0/marketplace/internal/controller/restapi"
	persistCartRepo "github.com/0sokrat0/marketplace/internal/repo/persistent/cart"
	persistCatalogRepo "github.com/0sokrat0/marketplace/internal/repo/persistent/catalog"
	persistOrderRepo "github.com/0sokrat0/marketplace/internal/repo/persistent/order"
	persistReviewRepo "github.com/0sokrat0/marketplace/internal/repo/persistent/review"
	persistUserRepo "github.com/0sokrat0/marketplace/internal/repo/persistent/user"
	"github.com/0sokrat0/marketplace/internal/usecase/cart"
	"github.com/0sokrat0/marketplace/internal/usecase/catalog"
	"github.com/0sokrat0/marketplace/internal/usecase/order"
	"github.com/0sokrat0/marketplace/internal/usecase/review"
	"github.com/0sokrat0/marketplace/internal/usecase/user"
	"github.com/0sokrat0/marketplace/pkg/httpserver"
	"github.com/0sokrat0/marketplace/pkg/jwt"
	"github.com/0sokrat0/marketplace/pkg/logger"
	"github.com/0sokrat0/marketplace/pkg/sqlite"
)

func NewHandler(db *sqlite.SQLite, jwtManager *jwt.Manager, l logger.Interface) http.Handler {
	catalogRepo := persistCatalogRepo.New(db)
	cartRepo := persistCartRepo.New(db)

	return restapi.NewRouter(
		user.New(persistUserRepo.New(db), jwtManager),
		catalog.New(catalogRepo),
		review.New(persistReviewRepo.New(db), catalogRepo),
		cart.New(cartRepo, catalogRepo),
		order.New(persistOrderRepo.New(db), cartRepo, catalogRepo),
		jwtManager,
		l,
	)
}

func Run(cfg *config.Config) {
	l := logger.New()

	db, err := sqlite.New(cfg.DB.Path)
	if err != nil {
		l.Fatal(fmt.Errorf("app - Run - sqlite.New: %w", err))
	}
	defer db.Close()

	if err := db.Migrate(context.Background(), os.DirFS(cfg.DB.MigrationsDir)); err != nil {
		l.Fatal(fmt.Errorf("app - Run - db.Migrate: %w", err))
	}

	jwtManager := jwt.New(cfg.JWT.Secret, cfg.JWT.Issuer, cfg.JWT.Audience, cfg.JWT.TokenExpiry)

	httpServer := httpserver.New(l, NewHandler(db, jwtManager, l), ":"+cfg.HTTP.Port)
	httpServer.Start()

	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)

	select {
	case sig := <-interrupt:
		l.Info("app - Run - signal", "signal", sig.String())
	case err = <-httpServer.Notify():
		l.Error(err, "app - Run - httpServer.Notify")
	}

	if err := httpServer.Shutdown(); err != nil {
		l.Error(err, "app - Run - httpServer.Shutdown")
	}
}
