FROM golang:latest

# Install build and packaging dependencies
RUN apt-get update && apt-get install -y \
    dpkg-dev \
    && rm -rf /var/lib/apt/lists/*

# Set working directory
WORKDIR /build

# This image is just a build environment
# The actual build happens via mounted volumes and commands

