package rbac

const (
	NodesReboot      = "nodes:reboot"
	NodesDrain       = "nodes:drain"
	PodsDelete       = "pods:delete"
	PodsRestart      = "pods:restart"
	DeploymentsRead  = "deployments:read"
	DeploymentsWrite = "deployments:write"
	ServicesWrite    = "services:write"
	YAMLApply        = "yaml:apply"
	HelmUninstall    = "helm:uninstall"
	HelmWrite        = "helm:write"
	ClustersDelete   = "clusters:delete"
	AlertsWrite      = "alerts:write"
	UsersAdmin       = "users:admin"
	AuditRead        = "audit:read"
)

var AllPermissions = []string{
	NodesReboot, NodesDrain, PodsDelete, PodsRestart,
	DeploymentsRead, DeploymentsWrite, ServicesWrite, YAMLApply, HelmUninstall, HelmWrite,
	ClustersDelete, AlertsWrite, UsersAdmin, AuditRead,
}

var viewerPermissions = map[string]bool{}

func HasPermission(role string, permissions []string, permission string) bool {
	if role == "admin" {
		return true
	}
	if role == "viewer" {
		return viewerPermissions[permission]
	}
	for _, value := range permissions {
		if value == permission || value == "*" {
			return true
		}
	}
	return false
}
