#!/bin/bash

set -e

echo "Post-Build"

# End-to-end behaviour is covered by the Go tests that run in the pre-build
# step (see cmd/*_test.go and main_test.go). This only checks that the binary
# that was just built starts.
./bin/sygkro_linux_amd64 version
