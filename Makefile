export CGO_ENABLED = 0
export GOPROXY = https://goproxy.cn,direct

LDFLAGS := -s -w

.PHONY: build run test clean

build:
	go build -ldflags="$(LDFLAGS)" -o dandelion .

run: build
	./dandelion

test:
	go test -v -count=1 -timeout 30s ./...

clean:
	rm -f dandelion
