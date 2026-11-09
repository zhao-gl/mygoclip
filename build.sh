#!/bin/sh
# Builds mygoclip with symbols stripped. On Windows use build.bat, which also
# marks the binary as a GUI program so no console window opens.
set -e
go build -trimpath -ldflags "-s -w" -o mygoclip .
