#!/bin/bash
set -e

VERSION=1.0.0
ARCH=armhf
PACKAGE_NAME=wol-bot
DEB_DIR=${PACKAGE_NAME}_${VERSION}_${ARCH}

echo "Building Debian package..."

# Create package structure
rm -rf ${DEB_DIR}
mkdir -p ${DEB_DIR}/DEBIAN
mkdir -p ${DEB_DIR}/usr/bin
mkdir -p ${DEB_DIR}/etc/${PACKAGE_NAME}
mkdir -p ${DEB_DIR}/lib/systemd/system

# Copy files
cp wol-bot ${DEB_DIR}/usr/bin/
# Copy config to /etc (marked as conffile to preserve on upgrades)
cp config/config.toml ${DEB_DIR}/etc/${PACKAGE_NAME}/
cp systemd/wol-bot.service ${DEB_DIR}/lib/systemd/system/
cp DEBIAN/control ${DEB_DIR}/DEBIAN/
cp DEBIAN/conffiles ${DEB_DIR}/DEBIAN/ 2>/dev/null || true
cp DEBIAN/postinst ${DEB_DIR}/DEBIAN/
cp DEBIAN/prerm ${DEB_DIR}/DEBIAN/
cp DEBIAN/postrm ${DEB_DIR}/DEBIAN/
chmod 755 ${DEB_DIR}/DEBIAN/postinst
chmod 755 ${DEB_DIR}/DEBIAN/prerm
chmod 755 ${DEB_DIR}/DEBIAN/postrm

# Build package
dpkg-deb --build ${DEB_DIR}

echo "Package created: ${DEB_DIR}.deb"

