package spec

import (
	"strings"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	s, err := Load([]byte(`
name: demo
image: traefik/whoami:v1.11
port: 80
domain: demo.127.0.0.1.nip.io
postgres:
  enabled: true
  password: local-dev-only
`))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if s.Replicas != 1 {
		t.Errorf("Replicas = %d, want 1", s.Replicas)
	}
	if s.HealthPath != "/" {
		t.Errorf("HealthPath = %q, want /", s.HealthPath)
	}
	if s.Postgres == nil {
		t.Fatal("Postgres is nil")
	}
	if s.Postgres.Image != defaultPostgresImage {
		t.Errorf("Postgres.Image = %q, want %q", s.Postgres.Image, defaultPostgresImage)
	}
	if s.Postgres.Storage != defaultPostgresSize {
		t.Errorf("Postgres.Storage = %q, want %q", s.Postgres.Storage, defaultPostgresSize)
	}
	if s.Backup == nil {
		t.Fatal("Backup should default on when Postgres is enabled")
	}
	if s.Backup.Schedule != defaultBackupCron {
		t.Errorf("Backup.Schedule = %q, want %q", s.Backup.Schedule, defaultBackupCron)
	}
	if s.Backup.RetentionDays != defaultRetentionDays {
		t.Errorf("Backup.RetentionDays = %d, want %d", s.Backup.RetentionDays, defaultRetentionDays)
	}
}

func TestLoadWithoutPostgres(t *testing.T) {
	s, err := Load([]byte(`
name: web
image: nginx:1.27-alpine
port: 80
domain: web.example.test
postgres:
  enabled: false
`))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if s.Postgres != nil {
		t.Errorf("Postgres = %#v, want nil", s.Postgres)
	}
	if s.Backup != nil {
		t.Errorf("Backup = %#v, want nil", s.Backup)
	}
}

func TestLoadErrors(t *testing.T) {
	tests := []struct {
		name string
		yaml string
		want string
	}{
		{
			name: "missing name",
			yaml: "image: nginx\nport: 80\ndomain: x.test\n",
			want: "name must be",
		},
		{
			name: "bad name",
			yaml: "name: Bad_Name\nimage: nginx\nport: 80\ndomain: x.test\n",
			want: "lowercase DNS label",
		},
		{
			name: "missing image",
			yaml: "name: demo\nport: 80\ndomain: x.test\n",
			want: "image is required",
		},
		{
			name: "bad port",
			yaml: "name: demo\nimage: nginx\nport: 70000\ndomain: x.test\n",
			want: "port must be",
		},
		{
			name: "domain with scheme",
			yaml: "name: demo\nimage: nginx\nport: 80\ndomain: https://x.test\n",
			want: "domain must be",
		},
		{
			name: "health path without slash",
			yaml: "name: demo\nimage: nginx\nport: 80\ndomain: x.test\nhealthPath: healthz\n",
			want: "healthPath must start with /",
		},
		{
			name: "postgres without password",
			yaml: "name: demo\nimage: nginx\nport: 80\ndomain: x.test\npostgres:\n  enabled: true\n",
			want: "postgres.password or postgres.existingSecret is required",
		},
		{
			name: "postgres with both password and existingSecret",
			yaml: "name: demo\nimage: nginx\nport: 80\ndomain: x.test\npostgres:\n  enabled: true\n  password: x\n  existingSecret: demo-secrets\n",
			want: "set only one of postgres.password or postgres.existingSecret",
		},
		{
			name: "backup without postgres",
			yaml: "name: demo\nimage: nginx\nport: 80\ndomain: x.test\nbackup:\n  schedule: \"0 2 * * *\"\n",
			want: "backup requires postgres",
		},
		{
			name: "bad r2 secret name",
			yaml: "name: demo\nimage: nginx\nport: 80\ndomain: x.test\npostgres:\n  enabled: true\n  password: x\nbackup:\n  r2Secret: Bad_Secret\n",
			want: "backup.r2Secret must be a lowercase DNS label",
		},
		{
			name: "unknown field",
			yaml: "name: demo\nimage: nginx\nport: 80\ndomain: x.test\nsurprise: true\n",
			want: "field surprise not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Load([]byte(tt.yaml))
			if err == nil {
				t.Fatalf("Load succeeded, want error containing %q", tt.want)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %q, want containing %q", err, tt.want)
			}
		})
	}
}
