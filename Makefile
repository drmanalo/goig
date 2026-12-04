.PHONY: build build-kafka test \
        k8s-build k8s-secret k8s-deploy k8s-restart k8s-redeploy k8s-status k8s-logs

IMAGE       = goig/tradingview:latest
KAFKA_IMAGE = goig/kafka-executor:latest
NAMESPACE   = trading

# ---------------------------------------------------------------------------
# Local development
# ---------------------------------------------------------------------------

build:
	docker build -t $(IMAGE) .

build-kafka:
	docker build -t $(KAFKA_IMAGE) -f cmd/kafka/Dockerfile .

test:
	go test ./...

# ---------------------------------------------------------------------------
# Kubernetes
# ---------------------------------------------------------------------------

k8s-build: build
	docker save $(IMAGE) | sudo k3s ctr images import -

## Create or update goig-secrets from .env
k8s-secret:
	@if [ ! -f .env ]; then \
		echo "ERROR: .env not found. Put the keys from k8s/secret.yaml.example in it."; \
		exit 1; \
	fi
	kubectl create namespace $(NAMESPACE) --dry-run=client -o yaml | kubectl apply -f -
	kubectl create secret generic goig-secrets -n $(NAMESPACE) --from-env-file=.env \
		--dry-run=client -o yaml | kubectl apply -f -

k8s-deploy:
	kubectl apply -f k8s/configmap.yaml -f k8s/tradingview.yaml -f k8s/ingress.yaml

k8s-restart:
	kubectl rollout restart deployment/tradingview -n $(NAMESPACE)
	kubectl rollout status deployment/tradingview -n $(NAMESPACE)

## After a code change
k8s-redeploy: k8s-build k8s-deploy k8s-restart

k8s-status:
	kubectl get all -n $(NAMESPACE) -l part-of=goig-system

k8s-logs:
	kubectl logs -n $(NAMESPACE) -l app=tradingview --follow --tail=100
