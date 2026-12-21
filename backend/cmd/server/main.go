package main

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"golang.org/x/crypto/bcrypt"

	appactivity "github.com/ProtosKey/searchive/backend/internal/application/activity"
	appcollaboration "github.com/ProtosKey/searchive/backend/internal/application/collaboration"
	appidentity "github.com/ProtosKey/searchive/backend/internal/application/identity"
	appindexing "github.com/ProtosKey/searchive/backend/internal/application/indexing"
	appmoderation "github.com/ProtosKey/searchive/backend/internal/application/moderation"
	appstorage "github.com/ProtosKey/searchive/backend/internal/application/storage"
	appworkspace "github.com/ProtosKey/searchive/backend/internal/application/workspace"
	"github.com/ProtosKey/searchive/backend/internal/infrastructure/config"
	"github.com/ProtosKey/searchive/backend/internal/infrastructure/objectstore"
	"github.com/ProtosKey/searchive/backend/internal/infrastructure/postgres"
	"github.com/ProtosKey/searchive/backend/internal/infrastructure/scheduler"
	"github.com/ProtosKey/searchive/backend/internal/infrastructure/security"
	grpctransport "github.com/ProtosKey/searchive/backend/internal/transport/grpc"
	httptransport "github.com/ProtosKey/searchive/backend/internal/transport/http"
	"github.com/ProtosKey/searchive/backend/internal/transport/http/middleware"
	"github.com/ProtosKey/searchive/backend/web"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		slog.Error("server exited with error", "error", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	cfg, err := config.Load(".env")
	if err != nil {
		return err
	}

	logger := newLogger(cfg.LogLevel)
	slog.SetDefault(logger)

	cmd := "serve"
	if len(args) > 0 {
		cmd = args[0]
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	switch cmd {
	case "migrate":
		sub := "up"
		if len(args) > 1 {
			sub = args[1]
		}
		return postgres.RunMigrations(ctx, cfg.DatabaseURL, cfg.DatabaseSchema, sub)
	case "serve":
		return serve(ctx, cfg, logger)
	default:
		return errors.New("usage: searchive-server [serve | migrate <up|down|status>]")
	}
}

func serve(ctx context.Context, cfg config.Config, logger *slog.Logger) error {
	pool, err := postgres.NewPool(ctx, cfg.DatabaseURL, cfg.DatabaseSchema, cfg.DBMaxConns)
	if err != nil {
		return err
	}
	defer pool.Close()

	signer, err := objectstore.NewMinIOSigner(objectstore.Config{
		Endpoint:  cfg.MinIOEndpoint,
		PublicURL: cfg.MinIOPublicURL,
		AccessKey: cfg.MinIOAccessKey,
		SecretKey: cfg.MinIOSecretKey,
		Bucket:    cfg.MinIOBucket,
		Region:    cfg.MinIORegion,
		UseSSL:    cfg.MinIOUseSSL,
	})
	if err != nil {
		return err
	}

	txManager := postgres.NewTxManager(pool)
	hasher := security.NewBcryptHasher(bcrypt.DefaultCost)
	tokens := security.NewTokenGenerator()
	jobNotifier := appindexing.NewNotifier()

	identityRepo := postgres.NewIdentityRepository(pool)
	workspaceRepo := postgres.NewWorkspaceRepository(pool)
	storageRepo := postgres.NewStorageRepository(pool)
	indexingRepo := postgres.NewIndexingRepository(pool)
	collaborationRepo := postgres.NewCollaborationRepository(pool)
	moderationRepo := postgres.NewModerationRepository(pool)
	activityRepo := postgres.NewActivityRepository(pool)

	authzSvc := appworkspace.NewAuthorizationService(workspaceRepo)
	activitySvc := appactivity.NewService(activityRepo, authzSvc)

	identitySvc := appidentity.NewService(
		identityRepo,
		txManager,
		hasher,
		tokens,
		activitySvc,
		appidentity.Config{
			DefaultQuotaBytes: cfg.DefaultQuotaBytes,
			SessionTTL:        cfg.SessionTTL,
		},
	)
	workspaceSvc := appworkspace.NewService(workspaceRepo, authzSvc, activitySvc)
	transferSvc := appworkspace.NewProjectTransferService(
		workspaceRepo,
		txManager,
		identitySvc,
		signer,
		tokens,
		activitySvc,
	)
	storageSvc := appstorage.NewService(appstorage.Dependencies{
		Repo:        storageRepo,
		TxManager:   txManager,
		Access:      authzSvc,
		Signer:      signer,
		QuotaReader: identitySvc,
		Activity:    activitySvc,
		JobNotifier: jobNotifier,
		Config: appstorage.Config{
			UploadTicketTTL: time.Hour,
			DownloadURLTTL:  15 * time.Minute,
			PreviewURLTTL:   15 * time.Minute,
			DefaultLockTTL:  2 * time.Hour,
		},
	})
	workerSvc := appindexing.NewWorkerService(
		indexingRepo,
		txManager,
		signer,
		jobNotifier,
		activitySvc,
		appindexing.WorkerServiceOptions{
			LeaseTTL:      5 * time.Minute,
			PresignURLTTL: 15 * time.Minute,
			PollInterval:  3 * time.Second,
		},
	)
	searchSvc := appindexing.NewSearchService(
		indexingRepo,
		txManager,
		authzSvc,
		signer,
		activitySvc,
		logger,
	)
	adminJobsSvc := appindexing.NewAdminJobsService(indexingRepo, authzSvc, jobNotifier)
	collaborationSvc := appcollaboration.NewService(collaborationRepo, txManager, authzSvc, activitySvc)
	moderationSvc := appmoderation.NewService(moderationRepo, txManager, authzSvc, activitySvc)

	maintenance := scheduler.NewMaintenanceScheduler(
		indexingRepo,
		jobNotifier,
		logger,
		scheduler.Options{
			ExpireInterval:     30 * time.Second,
			PurgeInterval:      time.Hour,
			TrashRetentionDays: cfg.TrashRetentionDays,
		},
	)

	distFS, err := fs.Sub(web.DistFS, "dist")
	if err != nil {
		return err
	}

	router := httptransport.NewRouter(httptransport.RouterDeps{
		SessionAuth: identitySvc,
		AccessRequestLimit: middleware.NewTokenBucketLimiter(middleware.RateLimiterConfig{
			Rate:  0.1,
			Burst: 5,
		}),
		AbuseReportLimit: middleware.NewTokenBucketLimiter(middleware.RateLimiterConfig{
			Rate:  0.1,
			Burst: 5,
		}),
		Auth:        httptransport.NewAuthHandler(identitySvc, cfg.CookieSecure),
		Users:       httptransport.NewUsersHandler(identitySvc, cfg.CookieSecure),
		Quota:       httptransport.NewQuotaHandler(identitySvc),
		Projects:    httptransport.NewProjectsHandler(workspaceSvc, transferSvc),
		Files:       httptransport.NewFilesHandler(storageSvc),
		Uploads:     httptransport.NewUploadsHandler(storageSvc),
		Versions:    httptransport.NewVersionsHandler(storageSvc),
		Locks:       httptransport.NewLocksHandler(storageSvc),
		Search:      httptransport.NewSearchHandler(searchSvc),
		AdminJobs:   httptransport.NewAdminJobsHandler(adminJobsSvc),
		Invitations: httptransport.NewInvitationsHandler(collaborationSvc),
		Requests:    httptransport.NewRequestsHandler(collaborationSvc),
		Comments:    httptransport.NewCommentsHandler(collaborationSvc),
		Moderation:  httptransport.NewModerationHandler(moderationSvc),
		Activity:    httptransport.NewActivityHandler(activitySvc),
		AdminAudit:  httptransport.NewAdminAuditHandler(activitySvc),
		SPAFS:       distFS,
	})

	grpcServer := grpctransport.NewGRPCServer(workerSvc, cfg.WorkerGRPCToken)
	grpcListener, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		return err
	}

	httpServer := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	runCtx, cancelRun := context.WithCancel(ctx)
	defer cancelRun()

	go maintenance.Run(runCtx)

	errCh := make(chan error, 2)
	go func() {
		logger.Info("http server listening", "addr", cfg.HTTPAddr)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()
	go func() {
		logger.Info("grpc server listening", "addr", cfg.GRPCAddr)
		if err := grpcServer.Serve(grpcListener); err != nil {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		cancelRun()
		grpcServer.GracefulStop()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(shutdownCtx)
		return err
	case <-ctx.Done():
		cancelRun()
		grpcServer.GracefulStop()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		return httpServer.Shutdown(shutdownCtx)
	}
}

func newLogger(level string) *slog.Logger {
	var lvl slog.Level
	switch strings.ToLower(level) {
	case "debug":
		lvl = slog.LevelDebug
	case "warn":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lvl}))
}
