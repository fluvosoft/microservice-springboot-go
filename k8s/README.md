# Kubernetes Deployment Guide

This directory contains Kubernetes manifests for deploying the microservice architecture.

## Prerequisites

- Kubernetes cluster (minikube, kind, or cloud provider)
- kubectl configured
- Docker images built and pushed to registry (or use local images)

## Deployment Steps

### 1. Create Namespace

```bash
kubectl apply -f namespace.yaml
```

### 2. Update Secrets

Edit `secret.yaml` with your Neon DB credentials:

```bash
kubectl apply -f secret.yaml
```

### 3. Apply ConfigMaps

```bash
kubectl apply -f configmap.yaml
```

### 4. Deploy Infrastructure (Kafka & Zookeeper)

```bash
kubectl apply -f kafka-deployment.yaml
```

Wait for Kafka to be ready:
```bash
kubectl wait --for=condition=ready pod -l app=kafka -n microservice-ns --timeout=300s
```

### 5. Deploy Services

```bash
# Deploy Go Service
kubectl apply -f go-deployment.yaml

# Deploy Spring Boot Service
kubectl apply -f springboot-deployment.yaml
```

### 6. Verify Deployment

```bash
# Check pods
kubectl get pods -n microservice-ns

# Check services
kubectl get svc -n microservice-ns

# Check logs
kubectl logs -f deployment/springboot-service -n microservice-ns
kubectl logs -f deployment/go-service -n microservice-ns
```

## Access Services

### Get Service URLs

```bash
# Spring Boot Service
kubectl get svc springboot-service -n microservice-ns

# Go Service
kubectl get svc go-service -n microservice-ns
```

### Port Forwarding (for local testing)

```bash
# Spring Boot
kubectl port-forward svc/springboot-service 8080:8080 -n microservice-ns

# Go Service
kubectl port-forward svc/go-service 8081:8081 -n microservice-ns
```

## Scaling

```bash
# Scale Spring Boot service
kubectl scale deployment springboot-service --replicas=3 -n microservice-ns

# Scale Go service
kubectl scale deployment go-service --replicas=3 -n microservice-ns
```

## Cleanup

```bash
kubectl delete namespace microservice-ns
```

## Notes

- Update image names in deployment files to match your registry
- Adjust resource limits based on your cluster capacity
- For production, use proper secrets management (e.g., Sealed Secrets, External Secrets)
- Consider using Ingress for external access instead of LoadBalancer
