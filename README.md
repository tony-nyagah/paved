# paved

A small golden-path platform for k3s.

`paved` takes one app spec and renders the Kubernetes resources for a small production-shaped app: namespace, Deployment, Service, Ingress, optional Postgres, and a backup CronJob that **restores the dump into a temporary database to prove the backup works**.

This is the platform layer I am building next to my self-hosting work:

- [`selfhost-provision`](https://github.com/tony-nyagah/selfhost-provision) provisions the server
- [`vps-selfhost-template`](https://github.com/tony-nyagah/vps-selfhost-template) is the Compose/Caddy era
- `paved` is the k3s/GitOps era

Working name. Early slice, not production-ready yet.

## Status

Current slice: **slice 3 — offsite backups and monitoring**.

Working on local k3s:

- app spec validation and defaults
- Kustomize output
- namespace, Deployment, Service, Ingress
- optional Postgres StatefulSet with PVC
- optional backup CronJob with restore verification and retention
- unit tests, plus `kubectl`/k3s smoke test
- TLS via cert-manager
- Argo CD GitOps layout
- Sealed Secrets support
- Oracle k3s deployment with Argo CD and cert-manager
- R2 offsite backups with byte-for-byte and restore verification

Not in this slice yet:

- Terraform/OpenTofu wiring
- Prometheus/Grafana and alerts
- sealed secrets
- NetworkPolicy (see known limitations)

## Quick start

Requirements: Go, `kubectl`, and a k3s cluster (the local `study`/`v330` cluster is enough).

```bash
make test
make render-demo
make validate-demo
make deploy-demo
```

`make deploy-demo` applies the generated manifests to the local cluster in namespace `paved-demo`.

Check the app:

```bash
curl -H 'Host: demo.127.0.0.1.nip.io' http://192.168.0.101/
```

On a different node IP, use that IP in place of `192.168.0.101`.

## App spec

```yaml
name: demo
image: traefik/whoami:v1.11
port: 80
domain: demo.127.0.0.1.nip.io
replicas: 1
healthPath: /
env:
  APP_ENV: local
postgres:
  enabled: true
  password: local-dev-only
backup:
  schedule: "0 2 * * *"
  retentionDays: 7
```

`paved render -f examples/demo.yaml -o build/demo` writes the manifests and a `kustomization.yaml`.

Default behavior:

- `replicas: 1`, `healthPath: /`
- Postgres defaults to `postgres:17-alpine`, `1Gi`
- If Postgres is enabled and `backup` is omitted, a nightly backup is enabled by default
- Postgres user is `paved`; database is the app name

For production/GitOps, set `postgres.existingSecret` instead of putting the password in the spec:

```yaml
postgres:
  enabled: true
  existingSecret: demo-secrets
```

`paved` then references that Secret instead of generating one. The Secret is created as a `SealedSecret` and committed to Git.

Enable TLS with cert-manager:

```yaml
tls:
  enabled: true
```

This adds a `Certificate` using the `letsencrypt-prod` `ClusterIssuer` and configures the Ingress for TLS. See `examples/oci-demo.yaml`.

Enable offsite R2 backups by referencing a Secret with the R2 credentials:

```yaml
backup:
  schedule: "0 2 * * *"
  r2Secret: demo-r2
```

The Secret must have `R2_ACCOUNT_ID`, `R2_ACCESS_KEY_ID`, `R2_SECRET_ACCESS_KEY`, and `R2_BUCKET`. The backup Job uploads the dump, downloads it again, compares it byte-for-byte, then restores from the downloaded copy before verifying the table count.

## What gets rendered

| Resource | Purpose |
|---|---|
| `Namespace` | `paved-<name>` |
| `ConfigMap` | app env plus Postgres connection details |
| `Secret` | Postgres password (local dev only for now) |
| `Deployment` | app container, probes, resource limits, rolling update |
| `Service` | ClusterIP for the app |
| `Ingress` | Traefik ingress for the app hostname |
| `StatefulSet` + `Service` | single Postgres instance with PVC |
| `PersistentVolumeClaim` | backup storage |
| `CronJob` | dump, restore into a temporary DB, verify, retain |
| `Kustomization` | one `kubectl apply -k` entry point |

## Backup verification

The backup CronJob does not just run `pg_dump`. It:

1. writes a custom-format dump
2. creates a temporary database
3. restores the dump into it
4. checks that the restored database answers queries
5. counts public tables and logs the result
6. drops the temporary database
7. deletes dumps older than the retention window

Run it manually from the demo:

```bash
kubectl -n paved-demo create job --from=cronjob/demo-backup demo-backup-test
kubectl -n paved-demo wait --for=condition=complete job/demo-backup-test --timeout=120s
kubectl -n paved-demo logs job/demo-backup-test
```

On the local demo this produced:

```text
backup written: /backups/demo-20261223T174000Z.dump (2622 bytes)
DROP DATABASE
CREATE DATABASE
restore verified: 1 public tables
retention applied: keeping 7 days
```

## Known limitations

- **Secrets are local-dev only.** `secret.yaml` contains the Postgres password in plain text so the demo is self-contained. Before GitOps, this moves to SOPS/age or Sealed Secrets.
- **No NetworkPolicy yet.** A podSelector-scoped ingress policy blocked same-node traffic to Postgres on the local k3s `v1.37.2` cluster during testing, while an `ipBlock` rule worked. I removed the policy from the default output until I verify the CNI/policy behavior instead of shipping a manifest that breaks backups.
- **No TLS yet.** The demo uses HTTP on the local cluster. cert-manager and TLS come with the Oracle/production step.
- **The demo app is `traefik/whoami`.** It proves routing, probes, Postgres, and backup/restore. The first real tenant comes next.

## Roadmap

- Slice 2: Oracle k3s, cert-manager, Argo CD, Sealed Secrets (done)
- Slice 3: Cloudflare R2 backups (done), external uptime check, Prometheus/Grafana, alerts
- Slice 4: one real tenant, load test, runbook, and the public case study

## Related

- [selfhost-provision](https://github.com/tony-nyagah/selfhost-provision)
- [vps-selfhost-template](https://github.com/tony-nyagah/vps-selfhost-template)
- [my-vps-setup](https://github.com/tony-nyagah/my-vps-setup) (private)

## License

MIT
