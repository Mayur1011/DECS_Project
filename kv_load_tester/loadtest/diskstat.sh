#!/bin/bash
# diskstat_iostat.sh - Production-ready disk monitoring using iostat

DEV=$1       # e.g., nvme0n1
INTERVAL=$2  # seconds (total duration)
OUTFILE=$3

# Write CSV header
echo "timestamp,util_percent,r_await,w_await,await,r_per_s,w_per_s,rkB_per_s,wkB_per_s" > "$OUTFILE"

echo "Monitoring $DEV for $INTERVAL seconds..."
echo "Output: $OUTFILE"
echo "Press Ctrl+C to stop early"

# Run iostat and parse output
# -x: extended statistics
# -d: device statistics only
# -k: use kilobytes
# 1: 1-second intervals
# $INTERVAL: number of reports
iostat -xdk "$DEV" 1 "$INTERVAL" | \
awk -v dev="$DEV" '
BEGIN {
    # Skip the first report (since boot stats)
    skip_first = 1
}
$1 == "Device" {
    # Header line - get column positions
    for (i=1; i<=NF; i++) {
        if ($i == "r/s") rcol = i
        if ($i == "w/s") wcol = i
        if ($i == "rkB/s") rkcol = i
        if ($i == "wkB/s") wkcol = i
        if ($i == "await") awaitcol = i
        if ($i == "r_await") rawaitcol = i
        if ($i == "w_await") wawaitcol = i
        if ($i == "%util" || $i == "util") utilcol = i
    }
    next
}
$1 == dev {
    if (skip_first) {
        skip_first = 0
        next
    }
    
    # Get timestamp
    cmd = "date +%s.%N"
    cmd | getline ts
    close(cmd)
    
    # Extract values
    util = (utilcol > 0) ? $utilcol : "0"
    r_await = (rawaitcol > 0) ? $rawaitcol : "0"
    w_await = (wawaitcol > 0) ? $wawaitcol : "0"
    await = (awaitcol > 0) ? $awaitcol : "0"
    r_per_s = (rcol > 0) ? $rcol : "0"
    w_per_s = (wcol > 0) ? $wcol : "0"
    rkB_per_s = (rkcol > 0) ? $rkcol : "0"
    wkB_per_s = (wkcol > 0) ? $wkcol : "0"
    
    # Print CSV line
    print ts "," util "," r_await "," w_await "," await "," r_per_s "," w_per_s "," rkB_per_s "," wkB_per_s
    fflush()
}' >> "$OUTFILE"

echo "Monitoring complete. Collected $(wc -l < "$OUTFILE") samples."
