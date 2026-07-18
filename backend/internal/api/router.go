package api

import (
	"github.com/gin-gonic/gin"
	"github.com/yashs/kubepilotgo/internal/handlers"
	"github.com/yashs/kubepilotgo/internal/middleware"
	"github.com/yashs/kubepilotgo/internal/rbac"
	"github.com/yashs/kubepilotgo/internal/services"
	appwebsocket "github.com/yashs/kubepilotgo/internal/websocket"
)

type Dependencies struct {
	JWTSecret         string
	AllowedOrigins    []string
	Health            *handlers.HealthHandler
	Auth              *handlers.AuthHandler
	Cluster           *handlers.ClusterHandler
	ClusterManagement *handlers.ClusterManagementHandler
	Nodes             *handlers.NodeHandler
	Metrics           *handlers.MetricsHandler
	Monitoring        *handlers.MonitoringHandler
	Helm              *handlers.HelmHandler
	Alerts            *handlers.AlertsHandler
	YAML              *handlers.YAMLHandler
	Pod               *handlers.PodHandler
	Deployment        *handlers.DeploymentHandler
	Scaling           *handlers.ScalingHandler
	Resources         *handlers.ResourceHandler
	Services          *handlers.ServiceHandler
	Preferences       *handlers.PreferencesHandler
	Users             *handlers.UsersHandler
	Groups            *handlers.GroupsHandler
	WebSocket         *appwebsocket.Handler
	AuthService       *services.AuthService
}

func NewRouter(deps Dependencies) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.CORS(deps.AllowedOrigins))
	router.Use(middleware.MaxBodySize(1 << 20))
	Register(router, deps)
	RegisterV1(router, deps)
	return router
}

func Register(router *gin.Engine, deps Dependencies) {
	group := router.Group("/api")
	group.GET("/health", deps.Health.Health)
	group.GET("/ready", deps.Health.Ready)
	group.POST("/auth/login", deps.Auth.Login)
	group.POST("/auth/refresh", deps.Auth.Refresh)
	group.POST("/auth/logout", deps.Auth.Logout)
	group.GET("/auth/oidc/status", deps.Auth.OIDCStatus)
	group.GET("/auth/oidc/login", deps.Auth.OIDCLogin)
	group.GET("/auth/oidc/callback", deps.Auth.OIDCCallback)

	protected := group.Group("/")
	protected.Use(middleware.JWTAuth(deps.JWTSecret, deps.AuthService))
	protected.Use(middleware.ResolveCluster())
	protected.Use(middleware.AuditWrites())
	protected.GET("/auth/me", deps.Auth.Me)
	protected.POST("/auth/api-keys", deps.Auth.CreateAPIKey)
	protected.GET("/auth/api-keys", deps.Auth.ListAPIKeys)
	protected.DELETE("/auth/api-keys/:id", deps.Auth.DeleteAPIKey)
	protected.GET("/dashboard/overview", deps.Cluster.Dashboard)

	if deps.ClusterManagement != nil {
		cm := deps.ClusterManagement
		protected.GET("/clusters", cm.List)
		protected.POST("/clusters", cm.Add)
		protected.POST("/clusters/import", cm.Import)
		protected.GET("/clusters/:id/health", cm.Health)
		protected.GET("/clusters/:id/version", cm.Version)
		protected.GET("/clusters/:id/apiserver", cm.APIServer)
		protected.GET("/clusters/:id/certificates", cm.Certificates)
		protected.GET("/clusters/:id/namespaces", cm.Namespaces)
		protected.GET("/clusters/:id", cm.Detail)
		protected.DELETE("/clusters/:id", middleware.RequirePermission(rbac.ClustersDelete), cm.Remove)
	}

	protected.GET("/cluster/info", deps.Cluster.Info)
	if deps.Nodes != nil {
		protected.GET("/nodes", deps.Nodes.List)
		protected.GET("/nodes/:name", deps.Nodes.Get)
		protected.POST("/nodes/:name/cordon", deps.Nodes.Cordon)
		protected.POST("/nodes/:name/uncordon", deps.Nodes.Uncordon)
		protected.POST("/nodes/:name/drain", middleware.RequirePermission(rbac.NodesDrain), deps.Nodes.Drain)
		protected.POST("/nodes/:name/reboot", middleware.RequirePermission(rbac.NodesReboot), deps.Nodes.Reboot)
	} else {
		protected.GET("/nodes", deps.Cluster.ListNodes)
	}
	protected.GET("/namespaces", deps.Cluster.ListNamespaces)

	if deps.Pod != nil {
		protected.GET("/pods", deps.Pod.List)
		protected.GET("/pods/logs", deps.Pod.Logs)
		protected.GET("/logs/download", deps.Pod.DownloadLogs)
		protected.GET("/pods/events", deps.Pod.Events)
		protected.GET("/pods/yaml", deps.Pod.YAML)
		protected.GET("/pods/usage", deps.Pod.Usage)
		protected.POST("/pods/restart", middleware.RequirePermission(rbac.PodsRestart), deps.Pod.Restart)
		protected.DELETE("/pods", middleware.RequirePermission(rbac.PodsDelete), deps.Pod.Delete)
	}
	registerWorkloadRoutes(protected, deps)
	registerResourceRoutes(protected, deps)

	protected.GET("/namespaces/:ns/pods", deps.Cluster.ListPods)
	protected.GET("/namespaces/:ns/pods/:name", deps.Cluster.GetPod)
	protected.GET("/namespaces/:ns/deployments", deps.Cluster.ListDeployments)
	protected.GET("/namespaces/:ns/deployments/:name", deps.Cluster.GetDeployment)
	protected.GET("/namespaces/:ns/services", deps.Cluster.ListServices)
	protected.GET("/namespaces/:ns/configmaps/:name", deps.Cluster.GetConfigMap)
	protected.GET("/yaml", deps.YAML.Get)
	protected.POST("/yaml/validate", deps.YAML.Validate)
	protected.POST("/yaml/apply", middleware.RequirePermission(rbac.YAMLApply), deps.YAML.Apply)
	protected.POST("/yaml/diff", deps.YAML.Diff)
	protected.GET("/metrics", deps.Metrics.Presets)
	protected.GET("/metrics/query", deps.Metrics.Query)
	protected.GET("/metrics/query_range", deps.Metrics.QueryRange)
	if deps.Monitoring != nil {
		protected.GET("/monitoring/status", deps.Monitoring.Status)
	}
	protected.GET("/helm/releases", deps.Helm.List)
	protected.GET("/helm/repos", deps.Helm.Repos)
	protected.POST("/helm/repos", middleware.RequirePermission(rbac.HelmWrite), deps.Helm.AddRepo)
	protected.DELETE("/helm/repos/:name", middleware.RequirePermission(rbac.HelmWrite), deps.Helm.RemoveRepo)
	protected.GET("/helm/charts", deps.Helm.Search)
	protected.POST("/helm/namespaces/:ns/releases", middleware.RequirePermission(rbac.HelmWrite), deps.Helm.Install)
	protected.PUT("/helm/namespaces/:ns/releases/:name", middleware.RequirePermission(rbac.HelmWrite), deps.Helm.Upgrade)
	protected.GET("/helm/namespaces/:ns/releases/:name/history", deps.Helm.History)
	protected.GET("/helm/namespaces/:ns/releases/:name/values", deps.Helm.Values)
	protected.DELETE("/helm/namespaces/:ns/releases/:name", middleware.RequirePermission(rbac.HelmUninstall), deps.Helm.Uninstall)
	protected.POST("/helm/namespaces/:ns/releases/:name/rollback", middleware.RequirePermission(rbac.HelmWrite), deps.Helm.Rollback)
	registerAlertRoutes(protected, deps)
	registerPreferenceRoutes(protected, deps)
	registerUserRoutes(protected, deps)
	registerScopedClusterRoutes(protected, deps)

	ws := router.Group("/ws")
	ws.Use(middleware.JWTAuth(deps.JWTSecret, deps.AuthService))
	ws.Use(middleware.ResolveCluster())
	ws.GET("/namespaces/:ns/pods/:name/logs", deps.WebSocket.StreamLogs)
	ws.GET("/namespaces/:ns/pods/:name/exec", deps.WebSocket.Exec)
}

// RegisterV1 preserves the legacy API while exposing identical versioned routes.
func RegisterV1(router *gin.Engine, deps Dependencies) {
	group := router.Group("/api/v1")
	group.GET("/health", deps.Health.Health)
	group.GET("/ready", deps.Health.Ready)
	group.POST("/auth/login", deps.Auth.Login)
	group.POST("/auth/refresh", deps.Auth.Refresh)
	group.POST("/auth/logout", deps.Auth.Logout)
	group.GET("/auth/oidc/status", deps.Auth.OIDCStatus)
	group.GET("/auth/oidc/login", deps.Auth.OIDCLogin)
	group.GET("/auth/oidc/callback", deps.Auth.OIDCCallback)
	protected := group.Group("/")
	protected.Use(middleware.JWTAuth(deps.JWTSecret, deps.AuthService))
	protected.Use(middleware.ResolveCluster())
	protected.Use(middleware.AuditWrites())
	protected.GET("/auth/me", deps.Auth.Me)
	protected.POST("/auth/api-keys", deps.Auth.CreateAPIKey)
	protected.GET("/auth/api-keys", deps.Auth.ListAPIKeys)
	protected.DELETE("/auth/api-keys/:id", deps.Auth.DeleteAPIKey)
	protected.GET("/dashboard/overview", deps.Cluster.Dashboard)
	if cm := deps.ClusterManagement; cm != nil {
		protected.GET("/clusters", cm.List)
		protected.POST("/clusters", cm.Add)
		protected.POST("/clusters/import", cm.Import)
		protected.GET("/clusters/:id/health", cm.Health)
		protected.GET("/clusters/:id/version", cm.Version)
		protected.GET("/clusters/:id/apiserver", cm.APIServer)
		protected.GET("/clusters/:id/certificates", cm.Certificates)
		protected.GET("/clusters/:id/namespaces", cm.Namespaces)
		protected.GET("/clusters/:id", cm.Detail)
		protected.DELETE("/clusters/:id", middleware.RequirePermission(rbac.ClustersDelete), cm.Remove)
	}
	protected.GET("/cluster/info", deps.Cluster.Info)
	if nodes := deps.Nodes; nodes != nil {
		protected.GET("/nodes", nodes.List)
		protected.GET("/nodes/:name", nodes.Get)
		protected.POST("/nodes/:name/cordon", nodes.Cordon)
		protected.POST("/nodes/:name/uncordon", nodes.Uncordon)
		protected.POST("/nodes/:name/drain", middleware.RequirePermission(rbac.NodesDrain), nodes.Drain)
		protected.POST("/nodes/:name/reboot", middleware.RequirePermission(rbac.NodesReboot), nodes.Reboot)
	} else {
		protected.GET("/nodes", deps.Cluster.ListNodes)
	}
	protected.GET("/namespaces", deps.Cluster.ListNamespaces)
	if pod := deps.Pod; pod != nil {
		protected.GET("/pods", pod.List)
		protected.GET("/pods/logs", pod.Logs)
		protected.GET("/logs/download", pod.DownloadLogs)
		protected.GET("/pods/events", pod.Events)
		protected.GET("/pods/yaml", pod.YAML)
		protected.GET("/pods/usage", pod.Usage)
		protected.POST("/pods/restart", middleware.RequirePermission(rbac.PodsRestart), pod.Restart)
		protected.DELETE("/pods", middleware.RequirePermission(rbac.PodsDelete), pod.Delete)
	}
	registerWorkloadRoutes(protected, deps)
	registerResourceRoutes(protected, deps)
	protected.GET("/namespaces/:ns/pods", deps.Cluster.ListPods)
	protected.GET("/namespaces/:ns/pods/:name", deps.Cluster.GetPod)
	protected.GET("/namespaces/:ns/deployments", deps.Cluster.ListDeployments)
	protected.GET("/namespaces/:ns/deployments/:name", deps.Cluster.GetDeployment)
	protected.GET("/namespaces/:ns/services", deps.Cluster.ListServices)
	protected.GET("/namespaces/:ns/configmaps/:name", deps.Cluster.GetConfigMap)
	protected.GET("/yaml", deps.YAML.Get)
	protected.POST("/yaml/validate", deps.YAML.Validate)
	protected.POST("/yaml/apply", middleware.RequirePermission(rbac.YAMLApply), deps.YAML.Apply)
	protected.POST("/yaml/diff", deps.YAML.Diff)
	protected.GET("/metrics", deps.Metrics.Presets)
	protected.GET("/metrics/query", deps.Metrics.Query)
	protected.GET("/metrics/query_range", deps.Metrics.QueryRange)
	if deps.Monitoring != nil {
		protected.GET("/monitoring/status", deps.Monitoring.Status)
	}
	protected.GET("/helm/releases", deps.Helm.List)
	protected.GET("/helm/repos", deps.Helm.Repos)
	protected.POST("/helm/repos", middleware.RequirePermission(rbac.HelmWrite), deps.Helm.AddRepo)
	protected.DELETE("/helm/repos/:name", middleware.RequirePermission(rbac.HelmWrite), deps.Helm.RemoveRepo)
	protected.GET("/helm/charts", deps.Helm.Search)
	protected.POST("/helm/namespaces/:ns/releases", middleware.RequirePermission(rbac.HelmWrite), deps.Helm.Install)
	protected.PUT("/helm/namespaces/:ns/releases/:name", middleware.RequirePermission(rbac.HelmWrite), deps.Helm.Upgrade)
	protected.GET("/helm/namespaces/:ns/releases/:name/history", deps.Helm.History)
	protected.GET("/helm/namespaces/:ns/releases/:name/values", deps.Helm.Values)
	protected.DELETE("/helm/namespaces/:ns/releases/:name", middleware.RequirePermission(rbac.HelmUninstall), deps.Helm.Uninstall)
	protected.POST("/helm/namespaces/:ns/releases/:name/rollback", middleware.RequirePermission(rbac.HelmWrite), deps.Helm.Rollback)
	registerAlertRoutes(protected, deps)
	registerPreferenceRoutes(protected, deps)
	registerUserRoutes(protected, deps)
	registerScopedClusterRoutes(protected, deps)
	ws := router.Group("/ws/v1")
	ws.Use(middleware.JWTAuth(deps.JWTSecret, deps.AuthService))
	ws.Use(middleware.ResolveCluster())
	ws.GET("/namespaces/:ns/pods/:name/logs", deps.WebSocket.StreamLogs)
	ws.GET("/namespaces/:ns/pods/:name/exec", deps.WebSocket.Exec)
}

func registerWorkloadRoutes(protected *gin.RouterGroup, deps Dependencies) {
	if d := deps.Deployment; d != nil {
		protected.GET("/deployments", middleware.RequirePermission(rbac.DeploymentsRead), d.List)
		protected.POST("/deployments", middleware.RequirePermission(rbac.DeploymentsWrite), d.Create)
		protected.PUT("/deployments", middleware.RequirePermission(rbac.DeploymentsWrite), d.Update)
		protected.DELETE("/deployments", middleware.RequirePermission(rbac.DeploymentsWrite), d.Delete)
		protected.POST("/deployments/scale", middleware.RequirePermission(rbac.DeploymentsWrite), d.Scale)
		protected.POST("/deployments/restart", middleware.RequirePermission(rbac.DeploymentsWrite), d.Restart)
		protected.POST("/deployments/rollback", middleware.RequirePermission(rbac.DeploymentsWrite), d.Rollback)
		protected.POST("/deployments/image", middleware.RequirePermission(rbac.DeploymentsWrite), d.Image)
		protected.GET("/deployments/history", middleware.RequirePermission(rbac.DeploymentsRead), d.History)
		protected.GET("/deployments/rollout", middleware.RequirePermission(rbac.DeploymentsRead), d.Rollout)
	}
	if s := deps.Scaling; s != nil {
		protected.GET("/hpa", middleware.RequirePermission(rbac.DeploymentsRead), s.ListHPA)
		protected.GET("/hpa/item", middleware.RequirePermission(rbac.DeploymentsRead), s.GetHPA)
		protected.POST("/hpa", middleware.RequirePermission(rbac.DeploymentsWrite), s.CreateHPA)
		protected.PUT("/hpa", middleware.RequirePermission(rbac.DeploymentsWrite), s.UpdateHPA)
		protected.DELETE("/hpa", middleware.RequirePermission(rbac.DeploymentsWrite), s.DeleteHPA)
		protected.GET("/vpa", middleware.RequirePermission(rbac.DeploymentsRead), s.ListVPA)
		protected.GET("/vpa/item", middleware.RequirePermission(rbac.DeploymentsRead), s.GetVPA)
		protected.GET("/cluster-autoscaler", middleware.RequirePermission(rbac.DeploymentsRead), s.ClusterAutoscaler)
	}
}

func registerResourceRoutes(protected *gin.RouterGroup, deps Dependencies) {
	if r := deps.Resources; r != nil {
		protected.GET("/resources/kinds", r.ListKinds)
		protected.GET("/resources", r.List)
		protected.GET("/resources/item", r.Get)
		protected.GET("/resources/yaml", r.YAML)
	}
	if s := deps.Services; s != nil {
		protected.GET("/services", s.List)
		protected.GET("/services/item", s.Get)
		protected.POST("/services", middleware.RequirePermission(rbac.ServicesWrite), s.Create)
		protected.PUT("/services", middleware.RequirePermission(rbac.ServicesWrite), s.Update)
		protected.DELETE("/services", middleware.RequirePermission(rbac.ServicesWrite), s.Delete)
	}
}

func registerAlertRoutes(protected *gin.RouterGroup, deps Dependencies) {
	if a := deps.Alerts; a != nil {
		protected.GET("/alerts", a.List)
		protected.POST("/alerts/silences", middleware.RequirePermission(rbac.AlertsWrite), a.Silence)
		protected.GET("/alerts/history", a.History)
		protected.GET("/alerts/acknowledgements", a.ListAcks)
		protected.POST("/alerts/acknowledge", middleware.RequirePermission(rbac.AlertsWrite), a.Acknowledge)
		protected.GET("/alerts/channels", a.ListChannels)
		protected.POST("/alerts/channels", middleware.RequirePermission(rbac.AlertsWrite), a.UpsertChannel)
		protected.DELETE("/alerts/channels/:id", middleware.RequirePermission(rbac.AlertsWrite), a.DeleteChannel)
		protected.POST("/alerts/channels/:id/test", middleware.RequirePermission(rbac.AlertsWrite), a.TestChannel)
	}
}

func registerPreferenceRoutes(protected *gin.RouterGroup, deps Dependencies) {
	if p := deps.Preferences; p != nil {
		protected.GET("/favorites", p.ListFavorites)
		protected.POST("/favorites", p.AddFavorite)
		protected.DELETE("/favorites/:id", p.RemoveFavorite)
		protected.GET("/saved-filters", p.ListFilters)
		protected.POST("/saved-filters", p.SaveFilter)
		protected.DELETE("/saved-filters/:id", p.DeleteFilter)
		protected.GET("/notification-settings", p.GetNotificationSettings)
		protected.PUT("/notification-settings", p.UpdateNotificationSettings)
		protected.GET("/audit", middleware.RequirePermission(rbac.AuditRead), p.ListAudit)
	}
}

func registerUserRoutes(protected *gin.RouterGroup, deps Dependencies) {
	if u := deps.Users; u != nil {
		protected.GET("/users", middleware.RequirePermission(rbac.UsersAdmin), u.List)
		protected.POST("/users", middleware.RequirePermission(rbac.UsersAdmin), u.Create)
		protected.PUT("/users/:id", middleware.RequirePermission(rbac.UsersAdmin), u.Update)
		protected.DELETE("/users/:id", middleware.RequirePermission(rbac.UsersAdmin), u.Delete)
		protected.GET("/rbac/permissions", middleware.RequirePermission(rbac.UsersAdmin), u.Permissions)
	}
	if g := deps.Groups; g != nil {
		protected.GET("/groups", middleware.RequirePermission(rbac.UsersAdmin), g.List)
		protected.POST("/groups", middleware.RequirePermission(rbac.UsersAdmin), g.Create)
		protected.PUT("/groups/:id", middleware.RequirePermission(rbac.UsersAdmin), g.Update)
		protected.DELETE("/groups/:id", middleware.RequirePermission(rbac.UsersAdmin), g.Delete)
		protected.GET("/groups/:id/members", middleware.RequirePermission(rbac.UsersAdmin), g.Members)
		protected.POST("/groups/:id/members", middleware.RequirePermission(rbac.UsersAdmin), g.AddMember)
		protected.DELETE("/groups/:id/members/:userId", middleware.RequirePermission(rbac.UsersAdmin), g.RemoveMember)
	}
}

// registerScopedClusterRoutes exposes /clusters/:id/... operational aliases.
func registerScopedClusterRoutes(protected *gin.RouterGroup, deps Dependencies) {
	scoped := protected.Group("/clusters/:id")
	scoped.Use(middleware.RequireResolvedCluster())
	if deps.Pod != nil {
		scoped.GET("/pods", deps.Pod.List)
		scoped.GET("/pods/logs", deps.Pod.Logs)
		scoped.GET("/pods/events", deps.Pod.Events)
		scoped.GET("/pods/yaml", deps.Pod.YAML)
	}
	if deps.Nodes != nil {
		scoped.GET("/nodes", deps.Nodes.List)
		scoped.GET("/nodes/:name", deps.Nodes.Get)
	}
	if deps.Deployment != nil {
		scoped.GET("/deployments", middleware.RequirePermission(rbac.DeploymentsRead), deps.Deployment.List)
	}
	if deps.Services != nil {
		scoped.GET("/services", deps.Services.List)
		scoped.GET("/services/item", deps.Services.Get)
	}
	if deps.Resources != nil {
		scoped.GET("/resources", deps.Resources.List)
		scoped.GET("/resources/item", deps.Resources.Get)
		scoped.GET("/resources/yaml", deps.Resources.YAML)
	}
	scoped.GET("/dashboard/overview", deps.Cluster.Dashboard)
	scoped.GET("/cluster/info", deps.Cluster.Info)
}
