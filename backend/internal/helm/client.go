package helm

import (
	"fmt"
	"os"
	"strings"

	"helm.sh/helm/v3/pkg/action"
	"helm.sh/helm/v3/pkg/chart/loader"
	"helm.sh/helm/v3/pkg/chartutil"
	"helm.sh/helm/v3/pkg/cli"
	"helm.sh/helm/v3/pkg/getter"
	"helm.sh/helm/v3/pkg/release"
	"helm.sh/helm/v3/pkg/repo"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/client-go/discovery"
	"k8s.io/client-go/discovery/cached/memory"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/restmapper"
	"k8s.io/client-go/tools/clientcmd"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api"
)

type Client struct {
	settings *cli.EnvSettings
	restCfg  *rest.Config
}

func New(restCfg *rest.Config, kubeconfigPath string) *Client {
	settings := cli.New()
	if kubeconfigPath != "" {
		settings.KubeConfig = kubeconfigPath
	}
	return &Client{settings: settings, restCfg: restCfg}
}

// NewFromRest binds Helm to an in-memory REST config for managed clusters.
func NewFromRest(restCfg *rest.Config) *Client {
	return &Client{settings: cli.New(), restCfg: restCfg}
}

type restClientGetter struct {
	restConfig *rest.Config
	namespace  string
}

func (g *restClientGetter) ToRESTConfig() (*rest.Config, error) {
	return rest.CopyConfig(g.restConfig), nil
}

func (g *restClientGetter) ToDiscoveryClient() (discovery.CachedDiscoveryInterface, error) {
	cfg, err := g.ToRESTConfig()
	if err != nil {
		return nil, err
	}
	discoveryClient, err := discovery.NewDiscoveryClientForConfig(cfg)
	if err != nil {
		return nil, err
	}
	return memory.NewMemCacheClient(discoveryClient), nil
}

func (g *restClientGetter) ToRESTMapper() (meta.RESTMapper, error) {
	discoveryClient, err := g.ToDiscoveryClient()
	if err != nil {
		return nil, err
	}
	mapper := restmapper.NewDeferredDiscoveryRESTMapper(discoveryClient)
	return restmapper.NewShortcutExpander(mapper, discoveryClient, nil), nil
}

func (g *restClientGetter) ToRawKubeConfigLoader() clientcmd.ClientConfig {
	cfg := clientcmdapi.NewConfig()
	cluster := &clientcmdapi.Cluster{Server: g.restConfig.Host}
	if len(g.restConfig.CAData) > 0 {
		cluster.CertificateAuthorityData = g.restConfig.CAData
	} else {
		cluster.InsecureSkipTLSVerify = g.restConfig.Insecure
	}
	auth := &clientcmdapi.AuthInfo{Token: g.restConfig.BearerToken}
	if len(g.restConfig.CertData) > 0 {
		auth.ClientCertificateData = g.restConfig.CertData
		auth.ClientKeyData = g.restConfig.KeyData
	}
	cfg.Clusters["cluster"] = cluster
	cfg.AuthInfos["user"] = auth
	cfg.Contexts["default"] = &clientcmdapi.Context{Cluster: "cluster", AuthInfo: "user", Namespace: g.namespace}
	cfg.CurrentContext = "default"
	return clientcmd.NewDefaultClientConfig(*cfg, &clientcmd.ConfigOverrides{Context: clientcmdapi.Context{Namespace: g.namespace}})
}

func (c *Client) actionConfig(namespace string) (*action.Configuration, error) {
	actionConfig := new(action.Configuration)
	if namespace == "" {
		namespace = "default"
	}
	var initErr error
	if c.restCfg != nil {
		initErr = actionConfig.Init(&restClientGetter{restConfig: c.restCfg, namespace: namespace}, namespace, os.Getenv("HELM_DRIVER"), func(format string, v ...interface{}) {
			_ = fmt.Sprintf(format, v...)
		})
	} else {
		initErr = actionConfig.Init(c.settings.RESTClientGetter(), namespace, os.Getenv("HELM_DRIVER"), func(format string, v ...interface{}) {
			_ = fmt.Sprintf(format, v...)
		})
	}
	if initErr != nil {
		return nil, initErr
	}
	return actionConfig, nil
}

type ReleaseInfo struct {
	Name       string `json:"name"`
	Namespace  string `json:"namespace"`
	Revision   int    `json:"revision"`
	Status     string `json:"status"`
	Chart      string `json:"chart"`
	AppVersion string `json:"appVersion"`
	Updated    string `json:"updated"`
}

type Repository struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type ChartInfo struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description"`
	AppVersion  string `json:"appVersion"`
	Repository  string `json:"repository"`
}

func toInfo(r *release.Release) ReleaseInfo {
	chart := ""
	appVer := ""
	if r.Chart != nil && r.Chart.Metadata != nil {
		chart = r.Chart.Metadata.Name + "-" + r.Chart.Metadata.Version
		appVer = r.Chart.Metadata.AppVersion
	}
	updated := ""
	if !r.Info.LastDeployed.IsZero() {
		updated = r.Info.LastDeployed.String()
	}
	return ReleaseInfo{
		Name:       r.Name,
		Namespace:  r.Namespace,
		Revision:   r.Version,
		Status:     r.Info.Status.String(),
		Chart:      chart,
		AppVersion: appVer,
		Updated:    updated,
	}
}

func (c *Client) List(namespace string, allNamespaces bool) ([]ReleaseInfo, error) {
	cfg, err := c.actionConfig(namespace)
	if err != nil {
		return nil, err
	}
	list := action.NewList(cfg)
	list.All = true
	list.AllNamespaces = allNamespaces
	releases, err := list.Run()
	if err != nil {
		return nil, err
	}
	out := make([]ReleaseInfo, 0, len(releases))
	for _, r := range releases {
		out = append(out, toInfo(r))
	}
	return out, nil
}

func (c *Client) Uninstall(namespace, name string) error {
	cfg, err := c.actionConfig(namespace)
	if err != nil {
		return err
	}
	un := action.NewUninstall(cfg)
	_, err = un.Run(name)
	return err
}

func (c *Client) Rollback(namespace, name string, revision int) error {
	cfg, err := c.actionConfig(namespace)
	if err != nil {
		return err
	}
	rb := action.NewRollback(cfg)
	rb.Version = revision
	return rb.Run(name)
}

func (c *Client) AddRepo(name, url string) error {
	name, url = strings.TrimSpace(name), strings.TrimSpace(url)
	if name == "" || url == "" {
		return fmt.Errorf("repository name and URL are required")
	}
	file := repo.NewFile()
	if existing, err := repo.LoadFile(c.settings.RepositoryConfig); err == nil {
		file = existing
	}
	file.Update(&repo.Entry{Name: name, URL: url})
	if err := file.WriteFile(c.settings.RepositoryConfig, 0o600); err != nil {
		return err
	}
	entry := file.Get(name)
	chartRepo, err := repo.NewChartRepository(entry, getter.All(c.settings))
	if err != nil {
		return err
	}
	_, err = chartRepo.DownloadIndexFile()
	return err
}

func (c *Client) ListRepos() ([]Repository, error) {
	file, err := repo.LoadFile(c.settings.RepositoryConfig)
	if os.IsNotExist(err) {
		return []Repository{}, nil
	}
	if err != nil {
		return nil, err
	}
	items := make([]Repository, 0, len(file.Repositories))
	for _, entry := range file.Repositories {
		items = append(items, Repository{Name: entry.Name, URL: entry.URL})
	}
	return items, nil
}

func (c *Client) RemoveRepo(name string) error {
	file, err := repo.LoadFile(c.settings.RepositoryConfig)
	if err != nil {
		return err
	}
	if !file.Remove(name) {
		return fmt.Errorf("repository %q not found", name)
	}
	return file.WriteFile(c.settings.RepositoryConfig, 0o600)
}

func (c *Client) SearchCharts(query string) ([]ChartInfo, error) {
	repositories, err := c.ListRepos()
	if err != nil {
		return nil, err
	}
	query = strings.ToLower(strings.TrimSpace(query))
	items := []ChartInfo{}
	for _, repository := range repositories {
		index, err := repo.LoadIndexFile(c.settings.RepositoryCache + "/" + repository.Name + "-index.yaml")
		if err != nil {
			continue
		}
		for name, versions := range index.Entries {
			for _, chart := range versions {
				if query != "" && !strings.Contains(strings.ToLower(name+" "+chart.Description), query) {
					continue
				}
				items = append(items, ChartInfo{Name: name, Version: chart.Version, Description: chart.Description, AppVersion: chart.AppVersion, Repository: repository.Name})
				break
			}
		}
	}
	return items, nil
}

func valuesFromYAML(raw string) (map[string]interface{}, error) {
	if strings.TrimSpace(raw) == "" {
		return map[string]interface{}{}, nil
	}
	values, err := chartutil.ReadValues([]byte(raw))
	if err != nil {
		return nil, err
	}
	return values.AsMap(), nil
}

func (c *Client) Install(namespace, name, chartRef, version, values string) (ReleaseInfo, error) {
	cfg, err := c.actionConfig(namespace)
	if err != nil {
		return ReleaseInfo{}, err
	}
	install := action.NewInstall(cfg)
	install.ReleaseName, install.Namespace, install.Version = name, namespace, version
	path, err := install.ChartPathOptions.LocateChart(chartRef, c.settings)
	if err != nil {
		return ReleaseInfo{}, err
	}
	chart, err := loader.Load(path)
	if err != nil {
		return ReleaseInfo{}, err
	}
	vals, err := valuesFromYAML(values)
	if err != nil {
		return ReleaseInfo{}, err
	}
	rel, err := install.Run(chart, vals)
	if err != nil {
		return ReleaseInfo{}, err
	}
	return toInfo(rel), nil
}

func (c *Client) Upgrade(namespace, name, chartRef, version, values string) (ReleaseInfo, error) {
	cfg, err := c.actionConfig(namespace)
	if err != nil {
		return ReleaseInfo{}, err
	}
	upgrade := action.NewUpgrade(cfg)
	upgrade.Namespace, upgrade.Version = namespace, version
	path, err := upgrade.ChartPathOptions.LocateChart(chartRef, c.settings)
	if err != nil {
		return ReleaseInfo{}, err
	}
	chart, err := loader.Load(path)
	if err != nil {
		return ReleaseInfo{}, err
	}
	vals, err := valuesFromYAML(values)
	if err != nil {
		return ReleaseInfo{}, err
	}
	rel, err := upgrade.Run(name, chart, vals)
	if err != nil {
		return ReleaseInfo{}, err
	}
	return toInfo(rel), nil
}

func (c *Client) History(namespace, name string) ([]ReleaseInfo, error) {
	cfg, err := c.actionConfig(namespace)
	if err != nil {
		return nil, err
	}
	releases, err := action.NewHistory(cfg).Run(name)
	if err != nil {
		return nil, err
	}
	items := make([]ReleaseInfo, 0, len(releases))
	for _, rel := range releases {
		items = append(items, toInfo(rel))
	}
	return items, nil
}

func (c *Client) Values(namespace, name string, all bool) (map[string]interface{}, error) {
	cfg, err := c.actionConfig(namespace)
	if err != nil {
		return nil, err
	}
	get := action.NewGetValues(cfg)
	get.AllValues = all
	return get.Run(name)
}
