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

    k6 run --quiet -e SCENARIO=get_popular -e VUS=$T -e DURATION=${DURATION}s -e VALUE_SIZE=1024 \
        k6_loadtest3.js > "results/loadtest_${T}threads.log" 2>&1

    # One line per run: threads,duration,popular_keys,throughput,response_time
    awk -v t=$T -v d=$DURATION '/^Popular Keys:/{k=$3} /^Average Throughput:/{o=$3} /^Average Response Time:/{r=$4}
        END{if(o!="") print t","d","k","o","r}' "results/loadtest_${T}threads.log" >> popular_keys.txt

    wait $PID_MONITOR

    echo "Finished $T threads. Results saved."
    echo "---------------------------------"
    
    sleep 60 
done

echo "All tests completed."
