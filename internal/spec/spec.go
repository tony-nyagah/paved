package spec

import (
	"bytes"
	"fmt"
	"os"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	defaultPostgresImage = "postgres:17-alpine"
	defaultPostgresSize  = "1Gi"
	defaultBackupImage   = "postgres:17-alpine"
	defaultBackupCron    = "0 2 * * *"
	defaultBackupSize    = "1Gi"
	defaultRetentionDays = 7
)

var (
	nameRE   = regexp.MustCompile(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`)
	domainRE = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9.-]*[a-zA-Z0-9])?$`)
	envRE    = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

// Spec is the input for one app on the platform.
type Spec struct {
	Name       string            `yaml:"name"`
	Image      string            `yaml:"image"`
	Port       int               `yaml:"port"`
	Domain     string            `yaml:"domain"`
	Replicas   int               `yaml:"replicas,omitempty"`
	HealthPath string            `yaml:"healthPath,omitempty"`
	Env        map[string]string `yaml:"env,omitempty"`
	Postgres   *PostgresSpec     `yaml:"postgres,omitempty"`
	Backup     *BackupSpec       `yaml:"backup,omitempty"`
}

type PostgresSpec struct {
	Enabled  bool   `yaml:"enabled"`
	Image    string `yaml:"image,omitempty"`
	Storage  string `yaml:"storage,omitempty"`
	Password string `yaml:"password,omitempty"`
}

type BackupSpec struct {
	Schedule      string `yaml:"schedule,omitempty"`
	Storage       string `yaml:"storage,omitempty"`
	RetentionDays int    `yaml:"retentionDays,omitempty"`
}

func LoadFile(path string) (*Spec, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return Load(data)
}

func Load(data []byte) (*Spec, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)

	var s Spec
	if err := dec.Decode(&s); err != nil {
		return nil, fmt.Errorf("parse app spec: %w", err)
	}
	s.applyDefaults()
	if err := s.Validate(); err != nil {
		return nil, err
	}
	return &s, nil
}

func (s *Spec) applyDefaults() {
	if s.Replicas == 0 {
		s.Replicas = 1
	}
	if s.HealthPath == "" {
		s.HealthPath = "/"
	}

	if s.Postgres != nil {
		if !s.Postgres.Enabled {
			s.Postgres = nil
		} else {
			if s.Postgres.Image == "" {
				s.Postgres.Image = defaultPostgresImage
			}
			if s.Postgres.Storage == "" {
				s.Postgres.Storage = defaultPostgresSize
			}
		}
	}

	if s.Backup != nil {
		if s.Backup.Schedule == "" {
			s.Backup.Schedule = defaultBackupCron
		}
		if s.Backup.Storage == "" {
			s.Backup.Storage = defaultBackupSize
		}
		if s.Backup.RetentionDays == 0 {
			s.Backup.RetentionDays = defaultRetentionDays
		}
	}

	// Postgres comes with backups unless the spec says otherwise.
	if s.Postgres != nil && s.Backup == nil {
		s.Backup = &BackupSpec{
			Schedule:      defaultBackupCron,
			Storage:       defaultBackupSize,
			RetentionDays: defaultRetentionDays,
		}
	}
}

func (s *Spec) Validate() error {
	if s.Name == "" || !nameRE.MatchString(s.Name) {
		return fmt.Errorf("name must be a lowercase DNS label: %q", s.Name)
	}
	if len("paved-"+s.Name) > 63 {
		return fmt.Errorf("name is too long; namespace paved-%s exceeds 63 characters", s.Name)
	}
	if strings.TrimSpace(s.Image) == "" {
		return fmt.Errorf("image is required")
	}
	if s.Port < 1 || s.Port > 65535 {
		return fmt.Errorf("port must be between 1 and 65535: %d", s.Port)
	}
	if s.Domain == "" || !domainRE.MatchString(s.Domain) {
		return fmt.Errorf("domain must be a hostname without a scheme or path: %q", s.Domain)
	}
	if s.Replicas < 1 {
		return fmt.Errorf("replicas must be at least 1: %d", s.Replicas)
	}
	if !strings.HasPrefix(s.HealthPath, "/") {
		return fmt.Errorf("healthPath must start with /: %q", s.HealthPath)
	}
	for key := range s.Env {
		if !envRE.MatchString(key) {
			return fmt.Errorf("env key is not a valid environment variable name: %q", key)
		}
	}
	if s.Postgres != nil {
		if s.Postgres.Password == "" {
			return fmt.Errorf("postgres.password is required (local dev only; seal it before GitOps)")
		}
	}
	if s.Backup != nil {
		if s.Postgres == nil {
			return fmt.Errorf("backup requires postgres.enabled: true")
		}
		if strings.TrimSpace(s.Backup.Schedule) == "" {
			return fmt.Errorf("backup.schedule is required")
		}
		if s.Backup.RetentionDays < 1 {
			return fmt.Errorf("backup.retentionDays must be at least 1: %d", s.Backup.RetentionDays)
		}
	}
	return nil
}
