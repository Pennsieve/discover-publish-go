.PHONY: build test test-ci test-integration package publish fmt vet tidy clean clean-ci docker-up docker-down

BINARY := publish
PKG := github.com/pennsieve/discover-publish-go
COMPOSE := docker-compose -f docker-compose.test.yml
IMAGE_TAG ?= latest
IMAGE_NAME := pennsieve/discover-publish-go

build:
	CGO_ENABLED=0 go build -o bin/$(BINARY) ./cmd/publish

test:
	go test ./...

# CI plumbing: same as `test`, kept as a separate target to mirror
# github-service so deploy scripts can use a stable name.
test-ci: test

test-integration: docker-up
	go test -tags integration -count=1 ./...
	$(COMPOSE) down -v

docker-up:
	$(COMPOSE) up -d
	@echo "waiting for services..."
	@sleep 5

docker-down:
	$(COMPOSE) down -v

# Build a Docker image. Used by the Jenkinsfile `Build` stage.
package:
	docker build -t $(IMAGE_NAME):$(IMAGE_TAG) .

# Push the image to the registry. Used by the Jenkinsfile `Build and Push` stage.
publish: package
	docker push $(IMAGE_NAME):$(IMAGE_TAG)

fmt:
	gofmt -s -w .

vet:
	go vet ./...

tidy:
	go mod tidy

clean:
	rm -rf bin/

clean-ci:
	@$(COMPOSE) down -v 2>/dev/null || true
	@rm -rf bin/
