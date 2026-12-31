# Flight Lookup recipes. Host builds need GTK4 and WebKitGTK 6.0.

binary := "bin/flight-lookup"
pi_binary := "bin/flight-lookup-linux-arm64"

default:
    @just --list

# Run windowed at 1024x600 for development.
dev:
    FLIGHT_LOOKUP_WINDOWED=1 go run . --windowed

# Build for this machine.
build:
    mkdir -p bin
    go build -trimpath -ldflags="-s -w" -o {{binary}} .

# Build a linux/arm64 binary for Raspberry Pi OS 64-bit.
# On an arm64 machine this is a native build. On amd64 it uses Docker/QEMU.
build-pi:
    mkdir -p bin
    if [ "$(uname -m)" = "aarch64" ] || [ "$(uname -m)" = "arm64" ]; then \
      CGO_ENABLED=1 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o {{pi_binary}} . ; \
    else \
      docker build --platform linux/arm64 -f Dockerfile.pi -t flight-lookup-pi . ; \
      docker run --rm --platform linux/arm64 -e GOFLAGS=-buildvcs=false -v "$PWD":/src -w /src flight-lookup-pi \
        go build -trimpath -ldflags="-s -w" -o {{pi_binary}} . ; \
    fi

# Unit tests. No network calls.
test:
    go test ./...

vet:
    go vet ./...

# Render the frontend at 1024x600 with mocked data and check fit.
screenshots:
    node scripts/fit-check.mjs
