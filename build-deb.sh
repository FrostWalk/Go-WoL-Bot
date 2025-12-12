#!/bin/bash
set -e

VERSION=1.0.0
ARCH=armhf
PACKAGE_NAME=wol-bot
DEB_FILE=${PACKAGE_NAME}_${VERSION}_${ARCH}.deb
IMAGE_NAME=wol-bot-builder

echo "Building Debian package using Docker..."

# Get current user ID and group ID
USER_ID=$(id -u)
GROUP_ID=$(id -g)

# Get the project root directory (where this script is located)
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# Build or use existing Docker image (only if it doesn't exist)
# To force a rebuild, delete the image first: docker rmi ${IMAGE_NAME}
if ! docker image inspect ${IMAGE_NAME} >/dev/null 2>&1; then
    echo "Building Docker image ${IMAGE_NAME}..."
    cd "${PROJECT_ROOT}"
    docker build -f Dockerfile -t ${IMAGE_NAME} .
    echo "Docker image ${IMAGE_NAME} ready."
else
    echo "Using existing Docker image ${IMAGE_NAME}."
    echo "  (To force rebuild, run: docker rmi ${IMAGE_NAME})"
fi

# Run build commands in a temporary container with mounted volume
# The container will be automatically removed after execution
echo "Running build inside container..."
docker run --rm \
    -v "${PROJECT_ROOT}:/build" \
    -w /build \
    -e USER_ID=${USER_ID} \
    -e GROUP_ID=${GROUP_ID} \
    ${IMAGE_NAME} \
    bash -c "
        set -e
        # Download Go dependencies
        go mod download
        
        # Build for ARM (strip debug symbols and trim paths, disable VCS stamping)
        GOOS=linux GOARCH=arm GOARM=7 go build -buildvcs=false -trimpath -ldflags='-s -w' -o wol-bot .
        
        # Verify binary was created
        if [ ! -f wol-bot ]; then
            echo 'ERROR: Build failed - wol-bot binary not found'
            exit 1
        fi
        
        # Create Debian package
        ./build-package.sh
        
        # Verify package was created
        if [ ! -f ${PACKAGE_NAME}_${VERSION}_${ARCH}.deb ]; then
            echo 'ERROR: Package creation failed'
            exit 1
        fi
        
        # Fix ownership of package file to match host user
        chown \${USER_ID}:\${GROUP_ID} ${PACKAGE_NAME}_${VERSION}_${ARCH}.deb 2>/dev/null || true
        
        # Clean up temporary build directory and binary if they still exist
        rm -rf ${PACKAGE_NAME}_${VERSION}_${ARCH} 2>/dev/null || true
        rm -f wol-bot 2>/dev/null || true
    "

echo "Package created: ${DEB_FILE}"
if [ -f "${PROJECT_ROOT}/${DEB_FILE}" ]; then
    echo "Owned by: $(stat -c '%U:%G' "${PROJECT_ROOT}/${DEB_FILE}")"
else
    echo "WARNING: Package file not found at ${PROJECT_ROOT}/${DEB_FILE}"
    exit 1
fi

