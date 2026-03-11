.PHONY: build test integration-test docker-up docker-down lint

build:
	go build ./cmd/auth-service
	go build ./cmd/ride-service
	go build ./cmd/notification-service

test:
	go test -v -race ./...

integration-test:
	go test -v -tags=integration ./tests/integration/...

lint:
	go vet ./...

docker-up:
	docker-compose up --build -d

docker-down:
	docker-compose down -v

k8s-deploy:
	kubectl apply -f k8s/namespace.yaml
	kubectl apply -f k8s/
