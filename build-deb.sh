#!/bin/bash
set -e

VERSION=1.0.0
ARCH=armhf
PACKAGE_NAME=wol-bot
DEB_FILE=${PACKAGE_NAME}_${VERSION}_${ARCH}.deb

echo "Building Debian package using Docker..."

# Get current user ID and group ID
USER_ID=$(id -u)
GROUP_ID=$(id -g)

# Build Docker image and create package
docker build -f Dockerfile -t wol-bot-builder .

# Create a container to extract the package
CONTAINER_ID=$(docker create wol-bot-builder)

# Copy the .deb file from container, preserving user permissions
docker cp ${CONTAINER_ID}:/package/${PACKAGE_NAME}_${VERSION}_${ARCH}.deb ./${DEB_FILE}

# Remove container
docker rm ${CONTAINER_ID}

# Fix ownership to current user
chown ${USER_ID}:${GROUP_ID} ${DEB_FILE}

echo "Package created: ${DEB_FILE}"
echo "Owned by: $(stat -c '%U:%G' ${DEB_FILE})"

