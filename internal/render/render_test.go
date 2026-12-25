package render

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/tony-nyagah/paved/internal/spec"
)

func TestRenderWithPostgresAndBackup(t *testing.T) {
	s, err := spec.Load([]byte(`
name: demo
image: traefik/whoami:v1.11
port: 80
domain: demo.127.0.0.1.nip.io
env:
  APP_ENV: local
postgres:
  enabled: true
  password: local-dev-only
`))
	if err != nil {
		t.Fatalf("load spec: %v", err)
	}

	dir := t.TempDir()
	files, err := Render(s, dir)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if len(files) != 11 {
		t.Errorf("rendered %d files, want 11", len(files))
	}

	expect := []string{
		"namespace.yaml",
		"configmap.yaml",
		"secret.yaml",
		"deployment.yaml",
		"service.yaml",
		"ingress.yaml",
		"postgres-service.yaml",
		"postgres-statefulset.yaml",
		"backup-pvc.yaml",
		"backup-cronjob.yaml",
		"kustomization.yaml",
	}
	for _, name := range expect {
		path := filepath.Join(dir, name)
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		var doc map[string]any
		if err := yaml.Unmarshal(data, &doc); err != nil {
			t.Errorf("%s is not valid YAML: %v", name, err)
		}
	}

	mustContain(t, dir, "namespace.yaml", "name: paved-demo")
	mustContain(t, dir, "deployment.yaml", "image: \"traefik/whoami:v1.11\"")
	mustContain(t, dir, "deployment.yaml", "readinessProbe:")
	mustContain(t, dir, "deployment.yaml", "name: POSTGRES_PASSWORD")
	mustContain(t, dir, "postgres-statefulset.yaml", "name: demo-postgres")
	mustContain(t, dir, "backup-cronjob.yaml", "pg_dump -Fc")
	mustContain(t, dir, "backup-cronjob.yaml", "pg_restore")
	mustContain(t, dir, "backup-cronjob.yaml", "restore verified")
	mustContain(t, dir, "kustomization.yaml", "backup-cronjob.yaml")
	if strings.Contains(read(t, dir, "kustomization.yaml"), "networkpolicy") {
		t.Error("kustomization still references networkpolicy")
	}
}

func TestRenderWithTLSAndExistingSecret(t *testing.T) {
	s, err := spec.Load([]byte(`
name: demo
image: traefik/whoami:v1.11
port: 80
domain: demo.nyagah.me
postgres:
  enabled: true
  existingSecret: demo-secrets
backup:
  r2Secret: demo-r2
tls:
  enabled: true
`))
	if err != nil {
		t.Fatalf("load spec: %v", err)
	}

	dir := t.TempDir()
	files, err := Render(s, dir)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	wantFiles := 11 // 10 + certificate; no generated secret
	if len(files) != wantFiles {
		t.Errorf("rendered %d files, want %d", len(files), wantFiles)
	}
	if _, err := os.Stat(filepath.Join(dir, "secret.yaml")); !os.IsNotExist(err) {
		t.Error("secret.yaml exists with existingSecret")
	}
	mustContain(t, dir, "certificate.yaml", "kind: Certificate")
	mustContain(t, dir, "certificate.yaml", "issuerRef:")
	mustContain(t, dir, "ingress.yaml", "secretName: demo-tls")
	mustContain(t, dir, "deployment.yaml", "name: demo-secrets")
	mustContain(t, dir, "backup-cronjob.yaml", "name: demo-r2")
	mustContain(t, dir, "backup-cronjob.yaml", "R2_ACCOUNT_ID")
	mustContain(t, dir, "backup-cronjob.yaml", "rclone copyto")
	mustContain(t, dir, "backup-cronjob.yaml", "offsite copy verified")
	if strings.Contains(read(t, dir, "kustomization.yaml"), "secret.yaml") {
		t.Error("kustomization references generated secret.yaml")
	}
}

func TestRenderWithoutPostgres(t *testing.T) {
	s, err := spec.Load([]byte(`
name: web
image: nginx:1.27-alpine
port: 8080
domain: web.example.test
`))
	if err != nil {
		t.Fatalf("load spec: %v", err)
	}

	dir := t.TempDir()
	files, err := Render(s, dir)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if len(files) != 6 {
		t.Errorf("rendered %d files, want 6", len(files))
	}

	for _, name := range []string{"secret.yaml", "postgres-service.yaml", "postgres-statefulset.yaml", "backup-pvc.yaml", "backup-cronjob.yaml"} {
		if _, err := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			t.Errorf("%s exists without postgres", name)
		}
	}
	mustContain(t, dir, "kustomization.yaml", "deployment.yaml")
	if strings.Contains(read(t, dir, "kustomization.yaml"), "postgres") {
		t.Error("kustomization references postgres without postgres enabled")
	}
}

func mustContain(t *testing.T, dir, name, want string) {
	t.Helper()
	if got := read(t, dir, name); !strings.Contains(got, want) {
		t.Errorf("%s does not contain %q", name, want)
	}
}

func read(t *testing.T, dir, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return string(data)
}
