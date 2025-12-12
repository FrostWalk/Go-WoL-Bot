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
cp debian/control ${DEB_DIR}/DEBIAN/
# Copy conffiles, filtering out empty lines
if [ -f debian/conffiles ]; then
    grep -v '^[[:space:]]*$' debian/conffiles > ${DEB_DIR}/DEBIAN/conffiles
fi
cp debian/postinst ${DEB_DIR}/DEBIAN/
cp debian/prerm ${DEB_DIR}/DEBIAN/
cp debian/postrm ${DEB_DIR}/DEBIAN/
chmod 755 ${DEB_DIR}/DEBIAN/postinst
chmod 755 ${DEB_DIR}/DEBIAN/prerm
chmod 755 ${DEB_DIR}/DEBIAN/postrm

# Build package
dpkg-deb --build ${DEB_DIR}

echo "Package created: ${DEB_DIR}.deb"

# Clean up temporary build directory and binary
rm -rf ${DEB_DIR}
rm -f wol-bot
echo "Cleaned up temporary build directory and binary"

