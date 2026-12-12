package main

import (
	"log/slog"
	"os"

	"github.com/assaidy/moon"
	"github.com/assaidy/moon/handlers/limiter"
	"github.com/assaidy/url_shortener/src/routes"
	auth_service "github.com/assaidy/url_shortener/src/services/auth"
	redirection_service "github.com/assaidy/url_shortener/src/services/redirection"
	shortening_service "github.com/assaidy/url_shortener/src/services/shortening"
	"github.com/assaidy/url_shortener/src/utils"
	"github.com/assaidy/workers"
	"github.com/assaidy/workers/lock"
	"github.com/charmbracelet/log"
	_ "github.com/joho/godotenv/autoload"
)

func main() {
	logger := slog.New(log.NewWithOptions(os.Stderr, log.Options{ReportTimestamp: true}))

	app := moon.New(
		moon.WithListenAddress(":3000"),
		moon.WithLogger(logger.WithGroup("moon")),
		moon.WithRequestLogging(true),
	)

	db := utils.ConnectToPostgres(moon.MustGetEnv("POSTGRES_URL"))
	defer db.Close()
	rdb := utils.ConnectToRedis(moon.MustGetEnv("REDIS_ADDRESS"))
	defer rdb.Close()

	workerManager := workers.NewWorkerManager(
		workers.WithLogger(logger.WithGroup("workers")),
		workers.WithLockGenerator(lock.NewRedisGenerator(rdb)),
	)

	authService := auth_service.New(db, rdb, logger, workerManager)
	shorteningService := shortening_service.New(db, rdb, logger, workerManager)
	redirectionService := redirection_service.New(db, rdb, logger, workerManager)

	app.SetDependency(logger)
	app.SetDependency(db)
	app.SetDependency(rdb)
	app.SetDependency[auth_service.Service](authService)
	app.SetDependency[shortening_service.Service](shorteningService)
	app.SetDependency[redirection_service.Service](redirectionService)

	rateLimitingStorage := limiter.NewRedisStorage()
	rateLimitingStorage.SetClient(rdb)

	routes.Map(app, routes.RoutesConfig{
		EnableRateLimiting: true,
		Storage:            rateLimitingStorage,
	})

	workerManager.Start()
	defer workerManager.Stop()

	err := app.RunUntilSignal()
	moon.Assert(err == nil, err)
}
