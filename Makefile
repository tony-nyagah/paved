SHELL := /bin/bash
BIN := bin/paved

.PHONY: build test vet fmt render-demo validate-demo deploy-demo delete-demo

build:
	go build -o $(BIN) ./cmd/paved

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w cmd internal

render-demo: build
	$(BIN) render -f examples/demo.yaml -o build/demo

validate-demo: render-demo
	kubectl kustomize build/demo >/dev/null
	kubectl apply --dry-run=client -f <(kubectl kustomize build/demo) >/dev/null

deploy-demo: render-demo
	kubectl apply -k build/demo
	kubectl -n paved-demo rollout status statefulset/demo-postgres --timeout=120s
	kubectl -n paved-demo rollout status deployment/demo --timeout=120s

delete-demo:
	kubectl delete namespace paved-demo --ignore-not-found
