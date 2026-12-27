#!/bin/sh
# Installs what the window build and the Xvfb scripts need on Ubuntu 24.04.
set -e
[ "$(id -u)" = 0 ] && SUDO= || SUDO=sudo
$SUDO apt-get update -qq
$SUDO apt-get install -y golang-go gcc \
	libgl1-mesa-dev libx11-dev libxrandr-dev libxinerama-dev libxcursor-dev \
	libxi-dev libxxf86vm-dev libxkbcommon-dev \
	xvfb xauth libgl1-mesa-dri libglx-mesa0 mesa-utils xdotool imagemagick
