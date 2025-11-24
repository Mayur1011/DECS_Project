import pandas as pd
import matplotlib.pyplot as plt
import glob
import re
import os

# --- Configuration for I/O Benchmark ---
DIRECTORY = "../ioresults/"
LOG_PATTERN = os.path.join(DIRECTORY, "loadtest_*threads.log")

# Assumed template for the I/O statistics file (Not used in the final version, but kept for context)
IO_FILE_TEMPLATE = os.path.join(DIRECTORY, "io_stats_{}threads.txt")

data = []

# --- NEW STEP B-1: Load the Aggregated I/O Summary Data ---
IO_SUMMARY_FILE = os.path.join(DIRECTORY, "benchmark_summary.csv")
io_summary_df = pd.DataFrame() # Initialize an empty DataFrame

if os.path.exists(IO_SUMMARY_FILE):
    try:
        # Load the summary file and set 'threads' as the index for quick lookup
        io_summary_df = pd.read_csv(IO_SUMMARY_FILE).set_index('threads')
        print(f"Successfully loaded I/O summary from {IO_SUMMARY_FILE}")
    except Exception as e:
        print(f"Error loading {IO_SUMMARY_FILE}: {e}")
else:
    print(f"Warning: Missing I/O summary file -> {IO_SUMMARY_FILE}")
    
log_files = glob.glob(LOG_PATTERN)

if not log_files:
    print(f"No log files found matching {LOG_PATTERN}")
    print("Please check your DIRECTORY variable at the top of the script.")

for log_filename in log_files:
    try:
        # --- STEP A: Parse the Load Test Log (Unchanged) ---
        with open(log_filename, 'r') as f:
            content = f.read()
            
        # 1. Extract Thread Count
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

        # --- MODIFIED STEP B: Look up I/O Utilization from Summary File ---
        
        avg_io_util = 0
        
        # We construct the filename using the thread count (OLD LOGIC - REMOVED)
        # io_filename = "../ioresults/benchmark_summary.csv" # OLD: Incorrect filename usage inside loop
        
        if not io_summary_df.empty and num_threads in io_summary_df.index:
             # Look up the 'avg_util' value for the current thread count
             avg_io_util = io_summary_df.loc[num_threads, 'avg_util']
        else:
             print(f"Warning: Could not find avg_util for {num_threads} threads in summary file.")
             
        # The 'else' block for os.path.exists(io_filename) from your snippet is now handled above.

        # --- MODIFIED STEP C: Append Data ---
        data.append({
            "num_threads": num_threads,
            "average_throughput": throughput,
            "average_response_time": response_time,
            # Changed key from 'cpu_utilization' to 'io_utilization'
            "io_utilization": avg_io_util 
        })

    except Exception as e:
        print(f"Error processing {log_filename}: {e}")

if data:
    # Create DataFrame and Sort by Threads (Critical for line graphs)
    df = pd.DataFrame(data)
    df = df.sort_values(by="num_threads")

    threads = df["num_threads"]
    x_pos = range(len(threads)) 

    # Plotting section updated for I/O Utilization
    fig, (ax1, ax2, ax3) = plt.subplots(3, 1, figsize=(10, 12), sharex=True)
    fig.suptitle("I/O Load Test", fontsize=16)

    # 1. Throughput (Unchanged)
    ax1.plot(x_pos, df["average_throughput"], marker='o', color='#1f77b4', linewidth=2)
    ax1.set_ylabel("Throughput (req/s)", fontweight='bold')
    ax1.grid(True, linestyle='--', alpha=0.6)
    ax1.set_title("System Throughput")

    # 2. Latency (Unchanged)
    ax2.plot(x_pos, df["average_response_time"], marker='o', color='#ff7f0e', linewidth=2)
    ax2.set_ylabel("Response Time (ms)", fontweight='bold')
    ax2.grid(True, linestyle='--', alpha=0.6)
    ax2.set_title("Average Latency")

    # 3. I/O Usage (Modified)
    # The dataframe column name is now 'io_utilization'
    ax3.plot(x_pos, df["io_utilization"], marker='o', color='#d62728', linewidth=2) 
    ax3.set_ylabel("Avg I/O Util (%)", fontweight='bold') # Y-axis label updated
    ax3.set_xlabel("Number of Threads", fontweight='bold')
    ax3.set_ylim(0, 105) 
    ax3.grid(True, linestyle='--', alpha=0.6)
    ax3.set_title("I/O Utilization (Disk/Network)") # Title updated

    # Set X-Ticks
    plt.xticks(x_pos, threads)
    
    plt.tight_layout(rect=[0, 0, 1, 0.97])
    plt.savefig("final_io_benchmark_graph.png") # Filename updated
    plt.show()

    # Print table for verification
    print("\n--- Processed Data ---")
    print(df.to_string(index=False))
else:
    print("No data found. Check directory path.")
