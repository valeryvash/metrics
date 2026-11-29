.PHONY: statictest sbuild abuild build sclean aclean clean test1 test2

statictest:
	STATIC_TEST=$$(command -v statictest); \
	echo "Using STATIC_TEST: $$STATIC_TEST"; \
	go vet -v -vettool=$$STATIC_TEST ./...

sbuild:
	go build -o ./cmd/server/server ./cmd/server/main.go

abuild:
	go build -o ./cmd/agent/agent ./cmd/agent/main.go

build: sbuild abuild

srun:
	go run ./cmd/server/main.go

arun:
	go run ./cmd/agent/main.go
	
sclean:
	rm ./cmd/server/server 

aclean:
	rm ./cmd/agent/agent

clean: sclean aclean

test1:
	metricstest_v2 -test.v -test.run="^TestIteration1$$" \
    -binary-path=cmd/server/server \
    -source-path=.

test2:
	metricstest_v2 -test.v -test.run="^TestIteration2[AB]*$$" \
	-source-path=. \
	-agent-binary-path=cmd/agent/agent

generate:
	@go generate ./...