#!/usr/bin/env bash
# Example check script for: whobrokemyai bisect --live --check ./examples/repro.sh
# Exit 0 = agent behavior is good; non-zero = still broken.
# WhoBrokeMyAI sets WHOBROKEMYAI_ENABLED to the comma-separated skill names under test.
set -euo pipefail
echo "enabled skills: ${WHOBROKEMYAI_ENABLED:-<none>} (${WHOBROKEMYAI_ENABLED_COUNT:-0})"
# Replace this with a real assertion against your agent, e.g.:
#   claude -p "your failing prompt" | grep -q "expected phrase"
# For demo purposes this script always "fails" so live bisect has something to cut.
exit 1
