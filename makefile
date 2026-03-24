.DEFAULT_GOAL:=gobuild
staticcheck:
	staticcheck .
.PHONY:staticcheck

linter:staticcheck
	golangci-lint run
.PHONY:linter

imports:linter
	goimports -l -w .
.PHONY:imports

gobuild:imports
	go run main.go -config Config/config.yaml
.PHONY:gobuild