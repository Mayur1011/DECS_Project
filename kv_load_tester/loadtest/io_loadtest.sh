#!/bin/bash

# Configuration
THREADS_LIST=(1 2 4 6 8 10 20 40 80) 
DURATION=300
DISK_DEV="nvme0n1"
RESULTS_DIR="./ioresults/"

mkdir -p "$RESULTS_DIR"

if [ ! -f "./diskstat.sh" ]; then
    echo "Error: diskstat.sh not found!"
    exit 1
fi

# Summary file
SUMMARY="$RESULTS_DIR/benchmark_summary.csv"
echo "threads,avg_util,max_util,avg_await,avg_throughput_ops,test_duration" > "$SUMMARY"

for T in "${THREADS_LIST[@]}"
do
    echo "[$(date '+%Y-%m-%d %H:%M:%S')] Running test with $T threads..."
    
    DISK_STATS_FILE="$RESULTS_DIR/disk_stats_${T}threads.csv"
    LOADTEST_LOG="$RESULTS_DIR/loadtest_${T}threads.log"
    
    # Start disk monitoring in background
    ./diskstat.sh "$DISK_DEV" "$DURATION" "$DISK_STATS_FILE" &
    PID_MONITOR=$!
    
    # Give monitoring script time to start
    sleep 2
    
    # Run the load test
    START_TIME=$(date +%s)
    k6 run --quiet -e SCENARIO=put_all -e VUS=$T -e DURATION=${DURATION}s -e VALUE_SIZE=100000 \
        k6_loadtest3.js > "$LOADTEST_LOG" 2>&1
    LOADTEST_EXIT=$?
    END_TIME=$(date +%s)
    ACTUAL_DURATION=$((END_TIME - START_TIME))
    
    # One line per run: threads,duration,throughput,response_time
    awk -v t=$T -v d=$DURATION '/^Average Throughput:/{o=$3} /^Average Response Time:/{r=$4}
        END{if(o!="") print t","d","o","r}' "$LOADTEST_LOG" >> put_all.txt
    
    # Wait for monitoring to complete
    wait $PID_MONITOR
    MONITOR_EXIT=$?
    
    # Check if both processes succeeded
    if [ $LOADTEST_EXIT -ne 0 ]; then
        echo "  WARNING: Load test failed (exit code: $LOADTEST_EXIT)"
    fi
    
    if [ $MONITOR_EXIT -ne 0 ]; then
        echo "  WARNING: Disk monitoring failed (exit code: $MONITOR_EXIT)"
    fi
    
    # Calculate statistics from disk stats
    if [ -f "$DISK_STATS_FILE" ] && [ $(wc -l < "$DISK_STATS_FILE") -gt 1 ]; then
        STATS=$(awk -F',' 'NR>1 {
            util+=$2; await+=$5; count++
            if($2>max_util) max_util=$2
        } 
        END {
            if(count>0) 
                print (util/count) "," max_util "," (await/count)
            else 
                print "0,0,0"
        }' "$DISK_STATS_FILE")
        
        AVG_UTIL=$(echo "$STATS" | cut -d',' -f1)
        MAX_UTIL=$(echo "$STATS" | cut -d',' -f2)
        AVG_AWAIT=$(echo "$STATS" | cut -d',' -f3)
    else
        AVG_UTIL="N/A"
        MAX_UTIL="N/A"
        AVG_AWAIT="N/A"
        echo "  WARNING: No disk stats collected"
    fi
    
    # Extract throughput from load test log (customize based on your output format)
    AVG_OPS=$(grep -i "throughput\|ops" "$LOADTEST_LOG" | tail -1 | grep -oP '\d+\.?\d*' | head -1)
    [ -z "$AVG_OPS" ] && AVG_OPS="N/A"
    
    # Save to summary
    echo "$T,$AVG_UTIL,$MAX_UTIL,$AVG_AWAIT,$AVG_OPS,$ACTUAL_DURATION" >> "$SUMMARY"
    
    # echo "  ✓ Completed: Avg Util=${AVG_UTIL}%, Max Util=${MAX_UTIL}%, Avg Await=${AVG_AWAIT}ms"
    # echo "  ✓ Files: $DISK_STATS_FILE, $LOADTEST_LOG"
    echo "---------------------------------"
    
    # Cooldown between tests
    if [ $T != ${THREADS_LIST[-1]} ]; then
        sync
        sleep 5
    fi
done
