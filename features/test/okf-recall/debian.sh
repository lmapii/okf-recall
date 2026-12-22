#!/bin/bash
set -e
source dev-container-features-test-lib
check "version" bash -c 'test "$(okf-recall --version)" = "okf-recall v0.1.0-rc.1"'
reportResults
