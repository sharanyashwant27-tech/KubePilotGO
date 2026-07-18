package kubernetes

import (
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"time"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

func NewFromKubeconfig(content []byte, contextName string) (*Clients, string, string, error) {
	raw, err := clientcmd.Load(content)
	if err != nil {
		return nil, "", "", fmt.Errorf("parse kubeconfig: %w", err)
	}
	if contextName == "" {
		contextName = raw.CurrentContext
	}
	if contextName == "" {
		for name := range raw.Contexts {
			contextName = name
			break
		}
	}
	if contextName == "" {
		return nil, "", "", fmt.Errorf("kubeconfig has no contexts")
	}
	overrides := &clientcmd.ConfigOverrides{CurrentContext: contextName}
	clientCfg := clientcmd.NewDefaultClientConfig(*raw, overrides)
	restCfg, err := clientCfg.ClientConfig()
	if err != nil {
		return nil, "", "", fmt.Errorf("build rest config: %w", err)
	}
	cs, err := kubernetes.NewForConfig(restCfg)
	if err != nil {
		return nil, "", "", fmt.Errorf("create clientset: %w", err)
	}
	return &Clients{Clientset: cs, Rest: restCfg}, contextName, restCfg.Host, nil
}

func ListContexts(content []byte) ([]string, string, error) {
	cfg, err := clientcmd.Load(content)
	if err != nil {
		return nil, "", err
	}
	names := make([]string, 0, len(cfg.Contexts))
	for name := range cfg.Contexts {
		names = append(names, name)
	}
	return names, cfg.CurrentContext, nil
}

type CertInfo struct {
	Name      string    `json:"name"`
	Subject   string    `json:"subject"`
	Issuer    string    `json:"issuer"`
	NotBefore time.Time `json:"notBefore"`
	NotAfter  time.Time `json:"notAfter"`
	DaysLeft  int       `json:"daysLeft"`
	Expired   bool      `json:"expired"`
	Source    string    `json:"source"`
}

func CertificateExpiry(content []byte, contextName string) ([]CertInfo, error) {
	cfg, err := clientcmd.Load(content)
	if err != nil {
		return nil, err
	}
	if contextName == "" {
		contextName = cfg.CurrentContext
	}
	ctx, ok := cfg.Contexts[contextName]
	if !ok {
		return nil, fmt.Errorf("context %q not found", contextName)
	}
	out := make([]CertInfo, 0)

	if cluster, ok := cfg.Clusters[ctx.Cluster]; ok {
		data := cluster.CertificateAuthorityData
		if len(data) == 0 && cluster.CertificateAuthority != "" {
			if b, err := os.ReadFile(cluster.CertificateAuthority); err == nil {
				data = b
			}
		}
		if certs, err := parseCerts(data, "certificate-authority"); err == nil {
			out = append(out, certs...)
		}
	}
	if auth, ok := cfg.AuthInfos[ctx.AuthInfo]; ok {
		data := auth.ClientCertificateData
		if len(data) == 0 && auth.ClientCertificate != "" {
			if b, err := os.ReadFile(auth.ClientCertificate); err == nil {
				data = b
			}
		}
		if certs, err := parseCerts(data, "client-certificate"); err == nil {
			out = append(out, certs...)
		}
	}
	return out, nil
}

func parseCerts(data []byte, source string) ([]CertInfo, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("no certificate data")
	}
	var infos []CertInfo
	rest := data
	for {
		var block *pem.Block
		block, rest = pem.Decode(rest)
		if block == nil {
			break
		}
		if block.Type != "CERTIFICATE" {
			continue
		}
		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			continue
		}
		infos = append(infos, certInfoFrom(cert, source))
	}
	if len(infos) > 0 {
		return infos, nil
	}
	cert, err := x509.ParseCertificate(data)
	if err != nil {
		return nil, err
	}
	return []CertInfo{certInfoFrom(cert, source)}, nil
}

func certInfoFrom(cert *x509.Certificate, source string) CertInfo {
	days := int(time.Until(cert.NotAfter).Hours() / 24)
	return CertInfo{
		Name:      cert.Subject.CommonName,
		Subject:   cert.Subject.String(),
		Issuer:    cert.Issuer.String(),
		NotBefore: cert.NotBefore,
		NotAfter:  cert.NotAfter,
		DaysLeft:  days,
		Expired:   time.Now().After(cert.NotAfter),
		Source:    source,
	}
}

func RestHost(restCfg *rest.Config) string {
	if restCfg == nil {
		return ""
	}
	return restCfg.Host
}
