import pandas as pd
import matplotlib.pyplot as plt
import glob
import re
import os

DIRECTORY = "../results/" 

LOG_PATTERN = os.path.join(DIRECTORY, "loadtest_*threads.log")
CPU_FILE_TEMPLATE = os.path.join(DIRECTORY, "cpu_stats_{}threads.txt")

data = []

log_files = glob.glob(LOG_PATTERN)

if not log_files:
    print(f"No log files found matching {LOG_PATTERN}")
    print("Please check your DIRECTORY variable at the top of the script.")

for log_filename in log_files:
    try:
        # --- STEP A: Parse the Load Test Log ---
        with open(log_filename, 'r') as f:
            content = f.read()
        
        # 1. Extract Thread Count from the file content
        threads_match = re.search(r"Number of Threads:\s+(\d+)", content)
        if not threads_match:
            print(f"Skipping {log_filename}: Could not find 'Number of Threads'")
            continue
            
        num_threads = int(threads_match.group(1))

        # 2. Extract Throughput
        throughput_match = re.search(r"Average Throughput:\s+([\d\.]+)", content)
        throughput = float(throughput_match.group(1)) if throughput_match else 0

        # 3. Extract Response Time
        response_match = re.search(r"Average Response Time:\s+([\d\.]+)", content)
        response_time = float(response_match.group(1)) if response_match else 0

        # --- STEP B: Parse the Corresponding CPU File ---
        # We construct the filename using the thread count we just found
        cpu_filename = CPU_FILE_TEMPLATE.format(num_threads)
        
        avg_cpu_util = 0
        if os.path.exists(cpu_filename):
            with open(cpu_filename, 'r') as f:
                cpu_lines = f.readlines()
            
            core_utils = []
            for line in cpu_lines:
                # Parse the lines that look like:
                # Average:       6   27.77    0.00 ...   36.02
                parts = line.split()
                if len(parts) > 3 and parts[0] == "Average:":
                    core_id = parts[1]
                    if core_id in ['6', '7']:
                        # The last column is %idle
                        # Formula: Utilization = 100 - %idle
                        idle_pct = float(parts[-1])
                        util_pct = 100.0 - idle_pct
                        core_utils.append(util_pct)
            
            if core_utils:
                avg_cpu_util = sum(core_utils) / len(core_utils)
            else:
                print(f"Warning: No 'Average' stats for core 6/7 in {cpu_filename}")
        else:
            print(f"Warning: Missing CPU file -> {cpu_filename}")

        # --- STEP C: Append Data ---
        data.append({
            "num_threads": num_threads,
            "average_throughput": throughput,
            "average_response_time": response_time,
            "cpu_utilization": avg_cpu_util
        })

    except Exception as e:
        print(f"Error processing {log_filename}: {e}")

if data:
    # Create DataFrame and Sort by Threads (Critical for line graphs)
    df = pd.DataFrame(data)
    df = df.sort_values(by="num_threads")

    threads = df["num_threads"]
    x_pos = range(len(threads)) 

    fig, (ax1, ax2, ax3) = plt.subplots(3, 1, figsize=(10, 12), sharex=True)
    fig.suptitle("CPU Load Test", fontsize=16)

    # 1. Throughput
    ax1.plot(x_pos, df["average_throughput"], marker='o', color='#1f77b4', linewidth=2)
    ax1.set_ylabel("Throughput (req/s)", fontweight='bold')
    ax1.grid(True, linestyle='--', alpha=0.6)
    ax1.set_title("System Throughput")

    # 2. Latency
    ax2.plot(x_pos, df["average_response_time"], marker='o', color='#ff7f0e', linewidth=2)
    ax2.set_ylabel("Response Time (ms)", fontweight='bold')
    ax2.grid(True, linestyle='--', alpha=0.6)
    ax2.set_title("Average Latency")

    # 3. CPU Usage
    ax3.plot(x_pos, df["cpu_utilization"], marker='o', color='#d62728', linewidth=2)
    ax3.set_ylabel("Avg CPU Util (%)", fontweight='bold')
    ax3.set_xlabel("Number of Threads", fontweight='bold')
    ax3.set_ylim(0, 105) 
    ax3.grid(True, linestyle='--', alpha=0.6)
    ax3.set_title("CPU Utilization (Avg of Core 6 & 7)")

    # Set X-Ticks
    plt.xticks(x_pos, threads)
    
    plt.tight_layout(rect=[0, 0, 1, 0.97])
    plt.savefig("final_benchmark_graph.png")
    plt.show()

    # Print table for verification
    print("\n--- Processed Data ---")
    print(df.to_string(index=False))
else:
    print("No data found. Check directory path.")
