package watcher

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
)

func TestGetKubeConfig_NoInCluster(t *testing.T) {
	_, err := getKubeConfig()
	if err == nil {
		t.Fatal("expected error when running outside a Kubernetes cluster")
	}
}

func TestGetKubeConfigFromFile_DefaultMissing(t *testing.T) {
	defer viper.Reset()

	oldHome := os.Getenv("HOME")
	defer os.Setenv("HOME", oldHome)

	tempDir := t.TempDir()
	os.Setenv("HOME", tempDir)

	viper.Set("KUBECONFIG", "")

	_, err := getKubeConfigFromFile()
	if err == nil {
		t.Fatal("expected error when KUBECONFIG is unset and default kubeconfig is missing")
	}
}

func TestGetKubeConfigFromFile_UsesKubeconfigPath(t *testing.T) {
	defer viper.Reset()
	tempDir := t.TempDir()
	kubeconfigPath := filepath.Join(tempDir, "config")

	configContent := `apiVersion: v1
kind: Config
clusters:
- name: test-cluster
  cluster:
    server: https://example.com
users:
- name: test-user
  user:
    token: dummy
contexts:
- name: test-context
  context:
    cluster: test-cluster
    user: test-user
current-context: test-context
`

	if err := os.WriteFile(kubeconfigPath, []byte(configContent), 0o600); err != nil {
		t.Fatalf("failed to write temp kubeconfig: %v", err)
	}

	viper.Set("KUBECONFIG", kubeconfigPath)

	cfg, err := getKubeConfigFromFile()
	if err != nil {
		t.Fatalf("expected config, got error: %v", err)
	}

	if cfg == nil {
		t.Fatal("expected non-nil rest.Config")
	}

	if cfg.Host != "https://example.com" {
		t.Fatalf("expected host https://example.com, got %s", cfg.Host)
	}
}
