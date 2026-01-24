#!/bin/bash

docker rmi kube-escalator:dev 

make docker-build-dev

skopeo copy \
  --dest-tls-verify=false \
  --dest-creds admin:Harbor12345 \
  docker-daemon:kube-escalator:dev \
  docker://cr01.home.lan/library/kube-escalator:dev

kubectl apply -k deploy/kubernetes
kubectl rollout restart deployment kube-escalator
