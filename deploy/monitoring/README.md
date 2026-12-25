# monitoring

`kube-prometheus-stack` on the Oracle k3s cluster.

## Install

```bash
helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
helm repo update
helm upgrade --install kube-prometheus-stack prometheus-community/kube-prometheus-stack \
  --namespace monitoring --create-namespace \
  --version 96.9.5 \
  -f deploy/monitoring/values.yaml
kubectl apply -f deploy/monitoring/rules/paved.yaml
```

Installed on `oci-k3s-01` on 2026-12-25.

## Access

```bash
# Prometheus
kubectl -n monitoring port-forward svc/kube-prometheus-stack-prometheus 9090:9090

# Grafana (user: admin)
kubectl -n monitoring port-forward svc/kube-prometheus-stack-grafana 3000:80
kubectl -n monitoring get secret kube-prometheus-stack-grafana -o jsonpath='{.data.admin-password}' | base64 -d

# Alertmanager
kubectl -n monitoring port-forward svc/kube-prometheus-stack-alertmanager 9093:9093
```

## Alerts

`rules/paved.yaml` adds:

- `PavedDemoDown` — the demo Deployment has no available replicas
- `PavedDemoBackupJobFailed` — a demo backup Job failed

Alert delivery to the Telegram bot is configured after the bot token/chat id are captured.
