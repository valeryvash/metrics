.PHONY: statictest sbuild abuild build sclean aclean clean test test0 test1 test2 test3 test4 test5 test6 test7 generate full lint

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

test0:
	go test -count=1 -v ./...

test1:
	metricstest_v2 -test.v -test.run="^TestIteration1$$" \
    -binary-path=cmd/server/server \
    -source-path=.

test2:
	metricstest_v2 -test.v -test.run="^TestIteration2[AB]*$$" \
	-source-path=. \
	-agent-binary-path=cmd/agent/agent

test3:
	metricstest_v2 -test.v -test.run="^TestIteration3[AB]*$$" \
    -source-path=. \
    -agent-binary-path=cmd/agent/agent \
    -binary-path=cmd/server/server

test4:
	SERVER_PORT=$$(random unused-port); \
	ADDRESS="localhost:$${SERVER_PORT}"; \
	TEMP_FILE=$(random tempfile); \
	echo "=== test4 === \r\n Using: port: $$SERVER_PORT | address: $$ADDRESS | tempfile: $$TEMP_FILE \r\n"; \
	echo "=== test4 === \r\n "; \
	metricstest_v2 -test.v -test.run="^TestIteration4$$" \
	-agent-binary-path=cmd/agent/agent \
	-binary-path=cmd/server/server \
	-server-port=$$SERVER_PORT \
	-source-path=.

test5:
	SERVER_PORT=$$(random unused-port); \
	ADDRESS="localhost:$${SERVER_PORT}"; \
	TEMP_FILE=$$(random tempfile); \
	echo "=== test5 === \r\n Using: port: $$SERVER_PORT | address: $$ADDRESS | tempfile: $$TEMP_FILE \r\n"; \
	echo "=== test5 === \r\n "; \
    metricstest_v2 -test.v -test.run=^TestIteration5$ \
    -agent-binary-path=cmd/agent/agent \
	-binary-path=cmd/server/server \
	-server-port=$$SERVER_PORT \
	-source-path=.

test6:
	SERVER_PORT=$$(random unused-port); \
	ADDRESS="localhost:$${SERVER_PORT}"; \
	TEMP_FILE=$$(random tempfile); \
	echo "=== test6 === \r\n Using: port: $$SERVER_PORT | address: $$ADDRESS | tempfile: $$TEMP_FILE \r\n"; \
	echo "=== test6 === \r\n "; \
    metricstest_v2 -test.v -test.run=^TestIteration6$ \
    -agent-binary-path=cmd/agent/agent \
	-binary-path=cmd/server/server \
	-server-port=$$SERVER_PORT \
	-source-path=.
	
test7:
	SERVER_PORT=$$(random unused-port); \
	ADDRESS="localhost:$${SERVER_PORT}"; \
	TEMP_FILE=$$(random tempfile); \
	echo "=== test7 === \r\n Using: port: $$SERVER_PORT | address: $$ADDRESS | tempfile: $$TEMP_FILE \r\n"; \
	echo "=== test7 === \r\n "; \
    metricstest_v2 -test.v -test.run=^TestIteration7$ \
    -agent-binary-path=cmd/agent/agent \
	-binary-path=cmd/server/server \
	-server-port=$$SERVER_PORT \
	-source-path=.
	
test8:
	SERVER_PORT=$$(random unused-port); \
	ADDRESS="localhost:$${SERVER_PORT}"; \
	TEMP_FILE=$$(random tempfile); \
	echo "=== test8 === \r\n Using: port: $$SERVER_PORT | address: $$ADDRESS | tempfile: $$TEMP_FILE \r\n"; \
	echo "=== test8 === \r\n "; \
    metricstest_v2 -test.v -test.run=^TestIteration8$ \
    -agent-binary-path=cmd/agent/agent \
	-binary-path=cmd/server/server \
	-server-port=$$SERVER_PORT \
	-source-path=.
	
test: statictest test0 test1 test2 test3 test4 test5 test6 test7 test8

lint:
	golangci-lint run

full: lint build test clean

generate:
	@go generate ./...
