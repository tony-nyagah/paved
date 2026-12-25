# deploy

GitOps and cluster add-ons for the Oracle k3s cluster (`oci-k3s-01`).

## Installed on the cluster

| Component | Version | Namespace |
|---|---|---|
| k3s | v1.37.2+k3s1 | system |
| cert-manager | v1.22.0 | `cert-manager` |
| Sealed Secrets | v0.41.2 | `kube-system` |
| Argo CD | v3.6.7 | `argocd` |

The `letsencrypt-prod` `ClusterIssuer` uses HTTP-01 through Traefik. It expects `demo.nyagah.me` to resolve directly to the Oracle public IP (`84.12.111.85`), not through the Cloudflare proxy.

## How the pieces fit

- `deploy/oci/demo/` is the committed Kustomize app for the demo tenant.
- `deploy/argocd/demo-application.yaml` tells Argo CD to watch `deploy/oci/demo` on `main`.
- Argo CD applies that directory automatically. The app is `Synced` in Argo when the cluster matches Git.
- `deploy/oci/demo/sealedsecret.yaml` is the encrypted Postgres password. Argo applies it, the Sealed Secrets controller decrypts it into the normal `demo-secrets` Secret in `paved-demo`. The plaintext is never committed.

## Argo CD in one minute

Argo CD is a GitOps controller that runs inside the cluster. It watches a Git repo path and continuously makes the cluster match it. It is not a CI builder; GitHub Actions builds and tests images, Argo deploys the manifests. The UI shows sync status, health, resource tree, and history. Changing Git changes the cluster; reverting the Git commit rolls it back.

Access the UI locally:

```bash
kubectl -n argocd port-forward svc/argocd-server 8080:443
# open https://localhost:8080, user: admin
kubectl -n argocd get secret argocd-initial-admin-secret -o jsonpath='{.data.password}' | base64 -d
```

The UI is intentionally not exposed publicly yet.

## Sealed Secrets in one minute

`kubeseal` encrypts a Kubernetes Secret with the cluster controller's public key, so the encrypted object can be committed to a public repo. The controller in the cluster decrypts it into a normal Secret. To regenerate the demo secret:

```bash
kubectl -n paved-demo create secret generic demo-secrets \
  --from-literal=postgres-password='...' \
  --dry-run=client -o yaml \
  | kubeseal --format yaml \
      --controller-namespace kube-system \
      --controller-name sealed-secrets-controller \
      > deploy/oci/demo/sealedsecret.yaml
```

## Apply the Argo CD Application

```bash
kubectl apply -f deploy/argocd/demo-application.yaml
```

## Next

- point `demo.nyagah.me` at `84.12.111.85` as a DNS-only A record
- add R2 offsite backup upload + restore verification
- add Prometheus/Grafana and a demo alert
