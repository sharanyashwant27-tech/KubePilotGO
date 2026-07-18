package main

import (
	"fmt"
	"net/http"

	"github.com/yashs/kubepilotgo/internal/alerts"
	"github.com/yashs/kubepilotgo/internal/api"
	"github.com/yashs/kubepilotgo/internal/config"
	"github.com/yashs/kubepilotgo/internal/database"
	"github.com/yashs/kubepilotgo/internal/handlers"
	"github.com/yashs/kubepilotgo/internal/helm"
	"github.com/yashs/kubepilotgo/internal/kubernetes"
	"github.com/yashs/kubepilotgo/internal/logs"
	"github.com/yashs/kubepilotgo/internal/middleware"
	"github.com/yashs/kubepilotgo/internal/prometheus"
	"github.com/yashs/kubepilotgo/internal/repository"
	"github.com/yashs/kubepilotgo/internal/services"
	"github.com/yashs/kubepilotgo/internal/utils"
	appwebsocket "github.com/yashs/kubepilotgo/internal/websocket"
	"go.uber.org/zap"
)

func main() {
	cfg := config.Load()
	log, err := logs.New()
	if err != nil {
		panic(err)
	}
	defer log.Sync() //nolint:errcheck

	db, err := database.Connect(cfg.DatabaseURL, log)
	if err != nil {
		log.Fatal("database connection failed", zap.Error(err))
	}
	if err := database.SeedAdmin(db, cfg.AdminUser, cfg.AdminPassword, log); err != nil {
		log.Fatal("seed admin failed", zap.Error(err))
	}
	middleware.SetAuditDB(db)

	kubernetesClient, err := kubernetes.New(cfg.KubeConfig)
	if err != nil {
		log.Warn("kubernetes client unavailable", zap.Error(err))
		kubernetesClient = nil
	} else {
		log.Info("kubernetes client ready")
	}
	cache := utils.NewCache(cfg.RedisURL, log)

	prometheusClient, err := prometheus.New(cfg.PrometheusURL)
	if err != nil {
		log.Warn("prometheus client unavailable", zap.Error(err))
		prometheusClient = nil
	}
	alertsClient := alerts.New(cfg.AlertManagerURL)

	var helmClient *helm.Client
	if kubernetesClient != nil {
		helmClient = helm.New(kubernetesClient.Rest, cfg.KubeConfig)
	}

	clusterRepo := repository.NewClusterRepository(db)
	scope := services.NewClusterScope(kubernetesClient, clusterRepo)

	userRepo := repository.NewUserRepository(db)
	authService := services.NewAuthService(
		userRepo, db, cfg.JWTSecret, cfg.AccessTTL, cfg.RefreshTTL,
		cfg.OIDCIssuerURL, cfg.OIDCClientID, cfg.OIDCClientSecret, cfg.OIDCRedirectURL,
	)
	clusterService := services.NewClusterService(kubernetesClient, cache, scope)
	nodeService := services.NewNodeService(kubernetesClient, scope)
	podService := services.NewPodService(kubernetesClient, scope)
	deploymentService := services.NewDeploymentService(kubernetesClient, scope)
	scalingService := services.NewScalingService(kubernetesClient, scope)
	resourceService := services.NewResourceService(kubernetesClient, scope)
	serviceService := services.NewServiceService(kubernetesClient, scope)
	prefsService := services.NewPreferencesService(db)
	alertsStore := services.NewAlertsStoreService(db, alertsClient)
	usersService := services.NewUsersService(userRepo, db)
	groupsService := services.NewGroupsService(db)
	notifyDispatch := services.NewNotificationDispatchService(db)
	clusterMgmt := services.NewClusterManagementService(clusterRepo)
	router := api.NewRouter(api.Dependencies{
		JWTSecret:         cfg.JWTSecret,
		AuthService:       authService,
		AllowedOrigins:    cfg.CORSAllowOrigins,
		Health:            &handlers.HealthHandler{DB: db},
		Auth:              &handlers.AuthHandler{Service: authService},
		Cluster:           &handlers.ClusterHandler{Service: clusterService},
		ClusterManagement: &handlers.ClusterManagementHandler{Service: clusterMgmt},
		Nodes:             &handlers.NodeHandler{Service: nodeService},
		Metrics:           &handlers.MetricsHandler{Prom: prometheusClient, Cache: cache},
		Monitoring:        &handlers.MonitoringHandler{PrometheusURL: cfg.PrometheusURL, AlertManagerURL: cfg.AlertManagerURL, GrafanaURL: cfg.GrafanaURL},
		Helm:              &handlers.HelmHandler{Helm: helmClient, Scope: scope},
		Alerts:            &handlers.AlertsHandler{AM: alertsClient, Store: alertsStore, Notify: notifyDispatch},
		YAML:              &handlers.YAMLHandler{Service: &services.YAMLService{K8s: kubernetesClient, Scope: scope}},
		Pod:               &handlers.PodHandler{Service: podService},
		Deployment:        &handlers.DeploymentHandler{Service: deploymentService},
		Scaling:           &handlers.ScalingHandler{Service: scalingService},
		Resources:         &handlers.ResourceHandler{Service: resourceService},
		Services:          &handlers.ServiceHandler{Service: serviceService},
		Preferences:       &handlers.PreferencesHandler{Service: prefsService},
		Users:             &handlers.UsersHandler{Service: usersService},
		Groups:            &handlers.GroupsHandler{Service: groupsService},
		WebSocket:         &appwebsocket.Handler{Kubernetes: kubernetesClient, Scope: scope, Log: log, DB: db},
	})

	address := fmt.Sprintf(":%s", cfg.Port)
	log.Info("starting server", zap.String("addr", address))
	if err := http.ListenAndServe(address, router); err != nil {
		log.Fatal("server stopped", zap.Error(err))
	}
}
