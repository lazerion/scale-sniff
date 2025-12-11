#!/bin/bash
echo "Validating deployments..."
kubectl get deployment nginx-demo -o jsonpath='{.status.readyReplicas}/{.spec.replicas}'
echo " nginx pods ready"
kubectl get deployment prometheus -o jsonpath='{.status.readyReplicas}/{.spec.replicas}'
echo " prometheus pods ready"

echo -e "\nTesting endpoints..."
kubectl run -it --rm validate --image=curlimages/curl --restart=Never -- \
  sh -c 'echo "NGINX: $(curl -s http://nginx-service/)" && \
         echo "NGINX Metrics available: $(curl -s -o /dev/null -w "%{http_code}" http://nginx-service:9113/metrics)" && \
         echo "Prometheus available: $(curl -s -o /dev/null -w "%{http_code}" http://prometheus-service:9090/-/healthy)"'