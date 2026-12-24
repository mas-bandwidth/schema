#!/bin/sh
# tools/s390x-toolchain.sh [all|qemu]: the big-endian jobs' cross toolchain and
# emulator (ci-full.yml and certify.yml, big-endian), at exact versions, on a
# GitHub-hosted ubuntu-24.04 machine. With `qemu`, the emulator alone: the Go
# leg cross-compiles with Go itself.
#
# WHY A SNAPSHOT. Ubuntu's archive keeps only the newest build of an updated
# package, so an exact version installs until the next update and is then gone:
# on 2026-12-24 every big-endian job stopped with "E: Version
# '1:8.2.2+ds-0ubuntu1.18' for 'qemu-user' was not found". snapshot.ubuntu.com
# serves the archive as it stood at a moment and keeps it, so SNAPSHOT and the
# pins below stay true together. To move a pin, move SNAPSHOT to a moment that
# carries the new version.
#
# The snapshot is added beside the machine's own sources, not in place of them:
# binutils-s390x-linux-gnu must match the native binutils-common the machine
# already has, which may be newer than the snapshot's. So every package that
# must agree with the compiler exactly is named here with its version.
set -eu

SNAPSHOT=20261201T000000Z
QEMU=1:8.2.2+ds-0ubuntu1.18
GCC=13.3.0-6ubuntu2~24.04.1cross1

want=${1:-all}
case "$want" in
all | qemu) ;;
*)
	echo "usage: tools/s390x-toolchain.sh [all|qemu]" >&2
	exit 2
	;;
esac

sudo tee /etc/apt/sources.list.d/schema-s390x-snapshot.list <<EOF
deb [arch=amd64 signed-by=/usr/share/keyrings/ubuntu-archive-keyring.gpg] https://snapshot.ubuntu.com/ubuntu/$SNAPSHOT noble-updates main universe
EOF
sudo apt-get update

set -- "qemu-user=$QEMU"
if [ "$want" = all ]; then
	for pkg in g++-13-s390x-linux-gnu gcc-13-s390x-linux-gnu cpp-13-s390x-linux-gnu \
		gcc-13-s390x-linux-gnu-base libstdc++-13-dev-s390x-cross \
		libgcc-13-dev-s390x-cross gcc-13-cross-base; do
		set -- "$@" "$pkg=$GCC"
	done
fi
sudo apt-get install -y --no-install-recommends "$@"
