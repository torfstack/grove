#!/bin/bash
set -euo pipefail
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
CGO_ENABLED=0 go test -c -o "$work/daemon.test" ./cmd/groved
docker run --rm --network none -i -v "$work/daemon.test:/daemon.test:ro" debian:13-slim bash -se <<'CONTAINER'
set -o pipefail
useradd -m -s /bin/sh grovefixture
for phase in first second; do
    echo "exec env GROVE_LOGIN_PHASE=$phase /daemon.test -test.v -test.run=^TestDaemonLoginCycle\$" > /home/grovefixture/.profile
    timeout 30 script -qec 'exec login -f grovefixture' /dev/null </dev/null | tee /tmp/login.log
    grep -q '^--- PASS: TestDaemonLoginCycle' /tmp/login.log
done
CONTAINER
