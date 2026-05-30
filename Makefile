.PHONY: build test \
        k8s-secret k8s-build k8s-deploy k8s-up \
        k8s-down k8s-status k8s-restart k8s-redeploy \
        k8s-logs-executor k8s-test-signal

# Deploys into the same k3d cluster as the java microservice
CLUSTER   = trading
NAMESPACE = trading

# ---------------------------------------------------------------------------
# Local development
# ---------------------------------------------------------------------------

build:
	docker build -t goig/kafka-executor:latest -f cmd/kafka/Dockerfile .

test:
	go test ./...

# ---------------------------------------------------------------------------
# Kubernetes — full lifecycle
# ---------------------------------------------------------------------------

## Create the goig-secrets from .env
k8s-secret:
	@if [ ! -f .env ]; then \
		echo "ERROR: .env not found. Copy k8s/secret.yaml.example and fill in IG credentials."; \
		exit 1; \
	fi
	kubectl create namespace $(NAMESPACE) --dry-run=client -o yaml | kubectl apply -f -
	kubectl create secret generic goig-secrets \
		--namespace $(NAMESPACE) \
		--from-env-file=.env \
		--dry-run=client -o yaml | kubectl apply -f -
	@echo "Secret 'goig-secrets' applied."

## Build Docker images and import them into the k3d cluster
k8s-build:
	docker build -t goig/kafka-executor:latest -f cmd/kafka/Dockerfile .
	k3d image import goig/kafka-executor:latest --cluster $(CLUSTER)
	@echo "Image imported into cluster '$(CLUSTER)'."

## Apply all goig manifests (assumes Kafka is already running in the cluster)
k8s-deploy:
	kubectl apply -f k8s/configmap.yaml
	kubectl apply -f k8s/deployment-executor.yaml
	@echo ""
	@echo "Deployed. Check status with: make k8s-status"

## One-shot: create secret → build → deploy
k8s-up: k8s-secret k8s-build k8s-deploy

## Tear down only goig resources
k8s-down:
	kubectl delete -f k8s/deployment-executor.yaml --ignore-not-found
	kubectl delete -f k8s/configmap.yaml --ignore-not-found
	kubectl delete secret goig-secrets -n $(NAMESPACE) --ignore-not-found

# ---------------------------------------------------------------------------
# Kubernetes BAU
# ---------------------------------------------------------------------------

k8s-status:
	kubectl get all -n $(NAMESPACE) -l part-of=goig-system

k8s-logs-executor:
	kubectl logs -n $(NAMESPACE) -l app=kafka-executor --follow --tail=100

## Rolling restart — picks up ConfigMap/Secret changes without downtime
k8s-restart:
	kubectl rollout restart deployment/kafka-executor -n $(NAMESPACE)

## Rebuild images and redeploy without touching the cluster or Kafka
k8s-redeploy: k8s-build k8s-deploy

## Publish a test signal to verify the kafka-executor picks it up end-to-end
k8s-test-signal:
	@echo '{"units":1,"price":1.0850,"stopLoss":1.0750,"takeProfit":1.1050,"action":"BUY","instrument":"EUR_USD","strategy":"PULLBACK_ACCEPTED","timestamp":"$(shell date -u +%Y-%m-%dT%H:%M:%SZ)"}' \
		| kubectl exec -i kafka-0 -n $(NAMESPACE) -- \
		  kafka-console-producer --broker-list localhost:9092 --topic trade-signals
	@echo "Signal published. Watch executor: make k8s-logs-executor"
