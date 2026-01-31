# Disable all the default make stuff
MAKEFLAGS += --no-builtin-rules
.SUFFIXES:

## Display a list of the documented make targets
.PHONY: help
help:
	@echo Documented Make targets:
	@perl -e 'undef $$/; while (<>) { while ($$_ =~ /## (.*?)(?:\n# .*)*\n.PHONY:\s+(\S+).*/mg) { printf "\033[36m%-30s\033[0m %s\n", $$2, $$1 } }' $(MAKEFILE_LIST) | sort

.PHONY: .FORCE
.FORCE:

build:
	go build ./cmd/

test:
	go vet ./...    
	go test ./... -cover -race

clean:
	rm -f score-pulumi
	rm -rf .score-pulumi
	rm -f Pulumi.*

build:
	make clean
	go build -o score-pulumi ./cmd
	go test ./...
	./score-pulumi init --no-sample

run:
	make clean
	go build -o score-pulumi ./cmd
	go test ./...
	./score-pulumi init --no-sample
	./score-pulumi generate testdata/input/score.yaml
