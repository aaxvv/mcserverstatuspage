#!/bin/sh

export GOOS="linux";
export GOARCH="arm";
export GOARM="6";
go build -o "build/server-arm" .
