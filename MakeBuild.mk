include .env
export $(shell sed 's/=.*//' .env)

TIMESTAMP := $(shell date +%s)
CURRENT_BRANCH := $(shell git rev-parse --abbrev-ref HEAD)
SUFFIX := dev
ifeq ($(CURRENT_BRANCH), master)
    SUFFIX := prod
endif

.PHONY: publish
publish:
	docker buildx build --platform=linux/amd64,linux/arm64 -t $(REGISTRY)/$(REPO):$(SUFFIX).$(TIMESTAMP) . --build-arg GIT_TOKEN=$(GIT_TOKEN) --push

