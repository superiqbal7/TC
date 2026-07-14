package server

import (
	"net/http"
	"strings"

	"tradieconnect/backend/internal/ai"
	adminhandler "tradieconnect/backend/internal/modules/admin/handler"
	adminrepository "tradieconnect/backend/internal/modules/admin/repository"
	adminservice "tradieconnect/backend/internal/modules/admin/service"
	authhandler "tradieconnect/backend/internal/modules/auth/handler"
	authmiddleware "tradieconnect/backend/internal/modules/auth/middleware"
	authrepository "tradieconnect/backend/internal/modules/auth/repository"
	authservice "tradieconnect/backend/internal/modules/auth/service"
	availabilityhandler "tradieconnect/backend/internal/modules/availability/handler"
	availabilityrepository "tradieconnect/backend/internal/modules/availability/repository"
	availabilityservice "tradieconnect/backend/internal/modules/availability/service"
	categorieshandler "tradieconnect/backend/internal/modules/categories/handler"
	categoriesrepository "tradieconnect/backend/internal/modules/categories/repository"
	categoriesservice "tradieconnect/backend/internal/modules/categories/service"
	customershandler "tradieconnect/backend/internal/modules/customers/handler"
	customersrepository "tradieconnect/backend/internal/modules/customers/repository"
	customersservice "tradieconnect/backend/internal/modules/customers/service"
	featureflagshandler "tradieconnect/backend/internal/modules/featureflags/handler"
	featureflagsrepository "tradieconnect/backend/internal/modules/featureflags/repository"
	featureflagsservice "tradieconnect/backend/internal/modules/featureflags/service"
	imagediagnosishandler "tradieconnect/backend/internal/modules/imagediagnosis/handler"
	imagediagnosisrepository "tradieconnect/backend/internal/modules/imagediagnosis/repository"
	imagediagnosisservice "tradieconnect/backend/internal/modules/imagediagnosis/service"
	jobshandler "tradieconnect/backend/internal/modules/jobs/handler"
	jobsrepository "tradieconnect/backend/internal/modules/jobs/repository"
	jobsservice "tradieconnect/backend/internal/modules/jobs/service"
	maintenancehandler "tradieconnect/backend/internal/modules/maintenance/handler"
	maintenancerepository "tradieconnect/backend/internal/modules/maintenance/repository"
	maintenanceservice "tradieconnect/backend/internal/modules/maintenance/service"
	matchinghandler "tradieconnect/backend/internal/modules/matching/handler"
	matchingrepository "tradieconnect/backend/internal/modules/matching/repository"
	matchingservice "tradieconnect/backend/internal/modules/matching/service"
	quoteanalysishandler "tradieconnect/backend/internal/modules/quoteanalysis/handler"
	quoteanalysisrepository "tradieconnect/backend/internal/modules/quoteanalysis/repository"
	quoteanalysisservice "tradieconnect/backend/internal/modules/quoteanalysis/service"
	quoteshandler "tradieconnect/backend/internal/modules/quotes/handler"
	quotesrepository "tradieconnect/backend/internal/modules/quotes/repository"
	quotesservice "tradieconnect/backend/internal/modules/quotes/service"
	reviewshandler "tradieconnect/backend/internal/modules/reviews/handler"
	reviewsrepository "tradieconnect/backend/internal/modules/reviews/repository"
	reviewsservice "tradieconnect/backend/internal/modules/reviews/service"
	tradieshandler "tradieconnect/backend/internal/modules/tradies/handler"
	tradiesrepository "tradieconnect/backend/internal/modules/tradies/repository"
	tradiesservice "tradieconnect/backend/internal/modules/tradies/service"
	"tradieconnect/backend/internal/platform/storage"
)

func (s *Server) newRouter() http.Handler {
	root := http.NewServeMux()
	root.HandleFunc("GET /health", s.handleLiveness)

	apiV1 := http.NewServeMux()
	apiV1.HandleFunc("GET /health", s.handleReadiness)

	// Future module routes should be registered here to keep API composition explicit.
	s.registerAPIRoutes(apiV1)

	root.Handle("/api/v1/", http.StripPrefix("/api/v1", apiV1))
	return root
}

func (s *Server) registerAPIRoutes(apiV1 *http.ServeMux) {
	var aiClient ai.AIClient
	if s.cfg.AI.Enabled && strings.TrimSpace(s.cfg.AI.APIKey) != "" {
		aiClient = ai.NewOpenAIClient(ai.OpenAIClientConfig{
			Enabled: s.cfg.AI.Enabled,
			BaseURL: s.cfg.AI.BaseURL,
			APIKey:  s.cfg.AI.APIKey,
			Model:   s.cfg.AI.Model,
			Timeout: s.cfg.AI.Timeout,
		})
	}
	var visionClient ai.VisionClient
	if s.cfg.AI.Enabled && strings.TrimSpace(s.cfg.AI.APIKey) != "" {
		visionClient = ai.NewOpenAIVisionClient(ai.OpenAIVisionClientConfig{
			Enabled: s.cfg.AI.Enabled,
			BaseURL: s.cfg.AI.BaseURL,
			APIKey:  s.cfg.AI.APIKey,
			Model:   s.cfg.AI.Model,
			Timeout: s.cfg.AI.Timeout,
		})
	}
	objectStore := storage.NewLocalStore(storage.LocalStoreConfig{
		RootDir:       s.cfg.Storage.UploadsDir,
		PublicBaseURL: s.cfg.Storage.UploadsBaseURL,
	})
	featureFlagsRepo := featureflagsrepository.New(s.db)
	featureFlagsSvc := featureflagsservice.New(featureFlagsRepo)
	featureFlagsAPI := featureflagshandler.New(featureFlagsSvc, s.logger)

	jobPlanner := ai.NewJobPlannerService(s.db, aiClient)
	aiAPI := ai.NewHandler(jobPlanner, s.logger, featureFlagsSvc)

	adminRepo := adminrepository.New(s.db)
	authRepo := authrepository.New(s.db)
	tokenManager := authservice.NewTokenManager(s.cfg.Auth.JWTSecret, s.cfg.Auth.JWTTTL)
	authSvc := authservice.New(authRepo, tokenManager)
	authMW := authmiddleware.New(tokenManager)
	authAPI := authhandler.New(authSvc, s.logger)
	categoriesRepo := categoriesrepository.New(s.db)
	categoriesSvc := categoriesservice.New(categoriesRepo)
	categoriesAPI := categorieshandler.New(categoriesSvc, s.logger)
	customersRepo := customersrepository.New(s.db)
	customersSvc := customersservice.New(customersRepo)
	customersAPI := customershandler.New(customersSvc, s.logger)
	matchingRepo := matchingrepository.New(s.db)
	matchingSvc := matchingservice.New(matchingRepo, featureFlagsSvc)
	matchingAPI := matchinghandler.New(matchingSvc, s.logger)
	quotesRepo := quotesrepository.New(s.db)
	quotesSvc := quotesservice.New(quotesRepo)
	quotesAPI := quoteshandler.New(quotesSvc, s.logger)
	quoteAnalysisRepo := quoteanalysisrepository.New(s.db)
	quoteAnalysisSvc := quoteanalysisservice.New(quoteAnalysisRepo, featureFlagsSvc)
	quoteAnalysisAPI := quoteanalysishandler.New(quoteAnalysisSvc, s.logger)
	reviewsRepo := reviewsrepository.New(s.db)
	reviewsSvc := reviewsservice.New(reviewsRepo)
	reviewsAPI := reviewshandler.New(reviewsSvc, s.logger)
	imageDiagnosisRepo := imagediagnosisrepository.New(s.db)
	imageDiagnosisSvc := imagediagnosisservice.New(imageDiagnosisRepo, objectStore, featureFlagsSvc, visionClient)
	imageDiagnosisAPI := imagediagnosishandler.New(imageDiagnosisSvc, s.logger)
	adminSvc := adminservice.New(adminRepo, categoriesSvc, reviewsSvc)
	adminAPI := adminhandler.New(adminSvc, s.logger)
	jobsRepo := jobsrepository.New(s.db)
	jobsSvc := jobsservice.New(jobsRepo, matchingSvc)
	jobsAPI := jobshandler.New(jobsSvc, s.logger)
	tradiesRepo := tradiesrepository.New(s.db)
	tradiesSvc := tradiesservice.New(tradiesRepo)
	tradiesAPI := tradieshandler.New(tradiesSvc, s.logger)
	availabilityRepo := availabilityrepository.New(s.db)
	availabilitySvc := availabilityservice.New(availabilityRepo, featureFlagsSvc)
	availabilityAPI := availabilityhandler.New(availabilitySvc, s.logger)
	maintenanceRepo := maintenancerepository.New(s.db)
	maintenanceSvc := maintenanceservice.New(maintenanceRepo, featureFlagsSvc)
	maintenanceAPI := maintenancehandler.New(maintenanceSvc, s.logger)

	aiAPI.RegisterRoutes(apiV1)
	featureFlagsAPI.RegisterRoutes(apiV1, authMW)
	authAPI.RegisterRoutes(apiV1, authMW)
	categoriesAPI.RegisterRoutes(apiV1, authMW)
	customersAPI.RegisterRoutes(apiV1, authMW)
	jobsAPI.RegisterRoutes(apiV1, authMW)
	matchingAPI.RegisterRoutes(apiV1, authMW)
	quotesAPI.RegisterRoutes(apiV1, authMW)
	quoteAnalysisAPI.RegisterRoutes(apiV1, authMW)
	reviewsAPI.RegisterRoutes(apiV1, authMW)
	imageDiagnosisAPI.RegisterRoutes(apiV1)
	adminAPI.RegisterRoutes(apiV1, authMW)
	tradiesAPI.RegisterRoutes(apiV1, authMW)
	availabilityAPI.RegisterRoutes(apiV1)
	maintenanceAPI.RegisterRoutes(apiV1, authMW)
}
