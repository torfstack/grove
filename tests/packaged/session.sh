#!/bin/bash
set -eu
xdpyinfo >/dev/null
grove-desktop &
exec openbox
