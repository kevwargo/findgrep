.PHONY: build install

build:
	go build

install:
	install findgrep -Dm755 /usr/bin/findgrep
