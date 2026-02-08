pwsh -Command { 
	$Env:GOOS="linux";
	$Env:GOARCH="arm";
	$Env:GOARM="6";
	go build -o "build/server-arm" .
}
