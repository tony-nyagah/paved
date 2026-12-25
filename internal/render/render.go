package render

import (
	"bytes"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"text/template"

	"github.com/tony-nyagah/paved/internal/spec"
)

//go:embed templates/*.yaml.tmpl
var templateFS embed.FS

type Data struct {
	Spec           *spec.Spec
	Namespace      string
	SecretName     string
	Postgres       bool
	Backup         bool
	TLS            bool
	ConfigData     bool
	GenerateSecret bool
	R2             bool
	R2Secret       string
}

type output struct {
	file  string
	tmpl  string
	needs func(Data) bool
}

var outputs = []output{
	{file: "namespace.yaml", tmpl: "namespace.yaml.tmpl"},
	{file: "configmap.yaml", tmpl: "configmap.yaml.tmpl"},
	{file: "secret.yaml", tmpl: "secret.yaml.tmpl", needs: func(d Data) bool { return d.GenerateSecret }},
	{file: "deployment.yaml", tmpl: "deployment.yaml.tmpl"},
	{file: "service.yaml", tmpl: "service.yaml.tmpl"},
	{file: "ingress.yaml", tmpl: "ingress.yaml.tmpl"},
	{file: "certificate.yaml", tmpl: "certificate.yaml.tmpl", needs: func(d Data) bool { return d.TLS }},
	{file: "postgres-service.yaml", tmpl: "postgres-service.yaml.tmpl", needs: func(d Data) bool { return d.Postgres }},
	{file: "postgres-statefulset.yaml", tmpl: "postgres-statefulset.yaml.tmpl", needs: func(d Data) bool { return d.Postgres }},
	{file: "backup-pvc.yaml", tmpl: "backup-pvc.yaml.tmpl", needs: func(d Data) bool { return d.Backup }},
	{file: "backup-cronjob.yaml", tmpl: "backup-cronjob.yaml.tmpl", needs: func(d Data) bool { return d.Backup }},
	{file: "kustomization.yaml", tmpl: "kustomization.yaml.tmpl"},
}

func Render(s *spec.Spec, outDir string) ([]string, error) {
	data := Data{
		Spec:           s,
		Namespace:      "paved-" + s.Name,
		SecretName:     s.Name + "-secrets",
		Postgres:       s.Postgres != nil,
		Backup:         s.Postgres != nil && s.Backup != nil,
		TLS:            s.TLS != nil,
		ConfigData:     len(s.Env) > 0 || s.Postgres != nil,
		GenerateSecret: s.Postgres != nil,
	}
	if s.Backup != nil && s.Backup.R2Secret != "" {
		data.R2 = true
		data.R2Secret = s.Backup.R2Secret
	}
	if s.Postgres != nil && s.Postgres.ExistingSecret != "" {
		data.SecretName = s.Postgres.ExistingSecret
		data.GenerateSecret = false
	}

	tmpl, err := template.New("").Funcs(template.FuncMap{
		"quote": strconv.Quote,
	}).ParseFS(templateFS, "templates/*.yaml.tmpl")
	if err != nil {
		return nil, fmt.Errorf("parse templates: %w", err)
	}

	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, fmt.Errorf("create output directory: %w", err)
	}

	var written []string
	for _, o := range outputs {
		if o.needs != nil && !o.needs(data) {
			continue
		}
		var buf bytes.Buffer
		if err := tmpl.ExecuteTemplate(&buf, o.tmpl, data); err != nil {
			return nil, fmt.Errorf("render %s: %w", o.file, err)
		}
		path := filepath.Join(outDir, o.file)
		if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
			return nil, fmt.Errorf("write %s: %w", path, err)
		}
		written = append(written, path)
	}

	return written, nil
}
