FROM debian:13-slim AS debian
RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
    ca-certificates build-essential dpkg-dev pkg-config libgtk-4-dev libwebkitgtk-6.0-dev desktop-file-utils xdg-utils
ENV FORMAT=deb

FROM ubuntu:24.04 AS ubuntu
RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
    ca-certificates build-essential dpkg-dev pkg-config libgtk-4-dev libwebkitgtk-6.0-dev desktop-file-utils xdg-utils
ENV FORMAT=deb

FROM fedora:45 AS fedora
RUN dnf install -y gcc gcc-c++ pkgconf-pkg-config gtk4-devel webkitgtk6.0-devel rpm-build desktop-file-utils diffutils xdg-utils tar gzip
ENV FORMAT=rpm

FROM archlinux:base AS arch
RUN pacman -Syu --noconfirm --needed base-devel gtk4 webkitgtk-6.0 xdg-utils desktop-file-utils
ENV FORMAT=arch
