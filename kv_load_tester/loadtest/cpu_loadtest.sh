#!/bin/bash

THREADS_LIST=(2 4 8 16 32 64 128 256 512 1024 2048 4096)

DURATION=300

echo "Starting Benchmarks..."
echo "---------------------------------"

for T in "${THREADS_LIST[@]}"
do
    echo "Running test with $T threads..."

    mpstat -P 6,7 $DURATION 1 > "./results/cpu_stats_${T}threads.txt" &
    PID_MONITOR=$!

    go run loadtest.go -threads=$T -duration=$DURATION -workload=get-popular -value-size=1024 > "results/loadtest_${T}threads.log" 2>&1

    wait $PID_MONITOR

    echo "Finished $T threads. Results saved."
    echo "---------------------------------"
    
    sleep 60 
done

echo "All tests completed."
