package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	core_config "github.com/LayMan011/Golang-My-Study/internal/core/config"
	core_logger "github.com/LayMan011/Golang-My-Study/internal/core/logger"
	core_pgx_pool "github.com/LayMan011/Golang-My-Study/internal/core/repository/postgres/pool/pgx"
	core_goredis_pool "github.com/LayMan011/Golang-My-Study/internal/core/repository/redis/pool/goredis"
	core_http_middleware "github.com/LayMan011/Golang-My-Study/internal/core/transport/http/middleware"
	core_http_server "github.com/LayMan011/Golang-My-Study/internal/core/transport/http/server"
	lessons_service "github.com/LayMan011/Golang-My-Study/internal/features/lessons/service"
	lessons_transport_http "github.com/LayMan011/Golang-My-Study/internal/features/lessons/transport/http"
	statistics_postgres_repository "github.com/LayMan011/Golang-My-Study/internal/features/statistics/repository/postgres"
	statistics_service "github.com/LayMan011/Golang-My-Study/internal/features/statistics/service"
	statistics_transport_http "github.com/LayMan011/Golang-My-Study/internal/features/statistics/transport/http"
	themes_user_postgres_repository "github.com/LayMan011/Golang-My-Study/internal/features/theme_users/repository/postgres"
	themes_user_redis_repository "github.com/LayMan011/Golang-My-Study/internal/features/theme_users/repository/redis"
	themes_user_service "github.com/LayMan011/Golang-My-Study/internal/features/theme_users/service"
	themes_user_transport_http "github.com/LayMan011/Golang-My-Study/internal/features/theme_users/transport/http"
	themes_postgres_repository "github.com/LayMan011/Golang-My-Study/internal/features/themes/repository/postgres"
	themes_redis_repository "github.com/LayMan011/Golang-My-Study/internal/features/themes/repository/redis"
	themes_service "github.com/LayMan011/Golang-My-Study/internal/features/themes/service"
	themes_transport_http "github.com/LayMan011/Golang-My-Study/internal/features/themes/transport/http"
	users_postgres_repository "github.com/LayMan011/Golang-My-Study/internal/features/users/repository/postgres"
	users_redis_repository "github.com/LayMan011/Golang-My-Study/internal/features/users/repository/redis"
	users_service "github.com/LayMan011/Golang-My-Study/internal/features/users/service"
	users_transport_http "github.com/LayMan011/Golang-My-Study/internal/features/users/transport/http"
	lessonscleanup "github.com/LayMan011/Golang-My-Study/internal/integrations/lessons/cleanup"
	cleanuppostgres "github.com/LayMan011/Golang-My-Study/internal/integrations/lessons/cleanup/postgres"
	lessonsgrpc "github.com/LayMan011/Golang-My-Study/internal/integrations/lessons/grpc"
	"go.uber.org/zap"

	_ "github.com/LayMan011/Golang-My-Study/docs"
)

// @title 		Golang My Project
// @version 	1.0
// @description Learning Progress REST-API scheme
// @host 		127.0.0.1:5050
// @BasePath 	/api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	cfg := core_config.NewConfigMust()
	time.Local = cfg.TimeZone

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT, syscall.SIGTERM,
	)
	defer cancel()

	logger, err := core_logger.NewLogger(core_logger.NewConfigMust())
	if err != nil {
		fmt.Println("failed to init application logger:", err)
		os.Exit(1)
	}
	defer logger.Close()

	logger.Debug("application time zone", zap.Any("zone", time.Local))

	logger.Debug("initiazling postgres connection pool")
	pool, err := core_pgx_pool.NewPool(
		ctx,
		core_pgx_pool.NewConfigMust(),
	)
	if err != nil {
		logger.Fatal("failed to init postgres connection pool", zap.Error(err))
	}
	defer pool.Close()

	logger.Debug("initiazling redis connection pool")

	redisConfig := core_goredis_pool.MustGetRedisConfig()
	redisClient := core_goredis_pool.CreateRedisClientMust(redisConfig)
	defer redisClient.Close()
	auth := core_http_middleware.AuthMiddleware(redisClient)

	logger.Debug("initializing feature", zap.String("feature", "lessons"))
	lessonsClient, err := lessonsgrpc.New(cfg.LessonsGRPCAddress)
	if err != nil {
		logger.Error("failed to create lessons client", zap.Error(err))
		return
	}
	defer lessonsClient.Close()

	cleanupStore := cleanuppostgres.NewStore(pool)
	if err := cleanupStore.Check(ctx); err != nil {
		logger.Fatal("failed to initialize lessons cleanup; apply database migrations", zap.Error(err))
	}

	cleanupWorker := lessonscleanup.NewWorker(cleanupStore, lessonsClient, logger.Logger)
	cleanupCtx, stopCleanup := context.WithCancel(ctx)
	cleanupDone := make(chan struct{})
	go func() {
		defer close(cleanupDone)
		cleanupWorker.Run(cleanupCtx)
	}()

	// Stop delivery before closing the gRPC client or PostgreSQL pool.
	defer func() {
		stopCleanup()
		<-cleanupDone
	}()

	logger.Debug("initializing feature", zap.String("feature", "themes_user"))
	themesUserRepository := themes_user_postgres_repository.NewThemeUserRepository(pool)
	themesUserRepositoryRedis := themes_user_redis_repository.NewThemesUserRepository(redisClient)
	themesUserService := themes_user_service.NewThemeUserService(themesUserRepository, themesUserRepositoryRedis)
	themesUserTransportHTTP := themes_user_transport_http.NewThemeUserHTTPHandler(themesUserService, auth, lessonsClient)

	logger.Debug("initializing feature", zap.String("feature", "users"))
	usersRepositoryPostgres := users_postgres_repository.NewUsersRepository(pool)
	usersRepositoryRedis := users_redis_repository.NewUsersRepository(redisClient)
	usersService := users_service.NewUsersService(usersRepositoryPostgres, usersRepositoryRedis, themesUserRepository, themesUserRepositoryRedis)
	usersTranspostHTTP := users_transport_http.NewUsersHTTPHandler(usersService, auth)

	logger.Debug("initializing feature", zap.String("feature", "themes"))
	themesRepositoryPostgres := themes_postgres_repository.NewThemeRepository(pool)
	themesRepositoryRedis := themes_redis_repository.NewThemesRepository(redisClient)
	themesService := themes_service.NewThemeService(themesRepositoryPostgres, themesRepositoryRedis, themesUserRepository, themesUserRepositoryRedis)
	themesTransportHTTP := themes_transport_http.NewThemesHTTPHandler(themesService, auth)

	lessonsService := lessons_service.NewLessonsService(lessonsClient, themesRepositoryPostgres, themesUserRepository)
	lessonsTransportHTTP := lessons_transport_http.NewLessonsHTTPHandler(lessonsService, auth)

	logger.Debug("initializing feature", zap.String("feature", "statistics"))
	statisticsRepository := statistics_postgres_repository.NewStatisticsRepository(pool)
	statisticsService := statistics_service.NewStatisticsService(statisticsRepository, lessonsClient)
	statisticsTransportHTTP := statistics_transport_http.NewStatisticsHTTPHandler(statisticsService, auth)

	logger.Debug("initializing HTTP server")
	httpServer := core_http_server.NewHTTPServer(
		core_http_server.NewConfigMust(),
		logger,
		core_http_middleware.CORS(),
		core_http_middleware.RequestID(),
		core_http_middleware.Logger(logger),
		core_http_middleware.Trace(),
		core_http_middleware.Panic(),
	)

	apiVersionRouterV1 := core_http_server.NewAPIVersionRouter(core_http_server.ApiVersion1)
	apiVersionRouterV1.RegisterRouters(usersTranspostHTTP.Routes()...)
	apiVersionRouterV1.RegisterRouters(themesTransportHTTP.Routes()...)
	apiVersionRouterV1.RegisterRouters(statisticsTransportHTTP.Routes()...)
	apiVersionRouterV1.RegisterRouters(themesUserTransportHTTP.Routes()...)
	apiVersionRouterV1.RegisterRouters(lessonsTransportHTTP.Routes()...)

	/*
		Example of usage apiVersionRouterV2 with separate Middlewares

		apiVersionRouterV2 := core_http_server.NewAPIVersionRouter(
			core_http_server.ApiVersion2,
			core_http_middleware.Dummy("api v2 middleware"),
		)
		apiVersionRouterV2.RegisterRouters(usersTranspostHTTP.Routes()...)
	*/

	httpServer.RegisterAPIRouters(
		apiVersionRouterV1,
		// apiVersionRouterV2,
	)

	httpServer.RegisterSwagger()

	if err := httpServer.Run(ctx); err != nil {
		logger.Error("HTTP server run error", zap.Error(err))
	}
}
