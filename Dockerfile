FROM golang:latest

# Install build and packaging dependencies
RUN apt-get update && apt-get install -y \
    dpkg-dev \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /package

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build for ARM (strip debug symbols and trim paths)
RUN GOOS=linux GOARCH=arm GOARM=7 go build -trimpath -ldflags="-s -w" -o wol-bot .

# Copy package files
COPY debian/ /package/DEBIAN/
COPY config/wol-bot.toml /package/config/
COPY systemd/wol-bot.service /package/systemd/

# Copy build script
COPY build-package.sh /package/build-package.sh
RUN chmod +x /package/build-package.sh

# Build the package
RUN /package/build-package.sh

