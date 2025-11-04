import pandas as pd
import matplotlib.pyplot as plt

# Read the text file (comma-separated, with header)
df = pd.read_csv('data/get_all.txt')

# Optional: remove whitespace from column names if any (your header has a space at the end)
df.columns = df.columns.str.strip()

# Plot setup
fig, ax1 = plt.subplots(figsize=(10,6))

# Plot average throughput (left y-axis)
color = 'tab:blue'
ax1.set_xlabel('Cache Size')
ax1.set_ylabel('Average Throughput (req/s)', color=color)
ax1.plot(df['cache_size'], df['average_throughput'], color=color, marker='o', label='Throughput')
ax1.tick_params(axis='y', labelcolor=color)
ax1.set_xscale('log')  # optional: log scale for wide cache sizes

# Plot average response time (right y-axis)
ax2 = ax1.twinx()
color = 'tab:red'
ax2.set_ylabel('Average Response Time (ms)', color=color)
ax2.plot(df['cache_size'], df['average_response_time'], color=color, marker='s', label='Response Time')
ax2.tick_params(axis='y', labelcolor=color)

# Title, grid, and layout
plt.title('Cache Size vs Throughput and Response Time')
plt.grid(True, which='both', linestyle='--', linewidth=0.5)
plt.tight_layout()
plt.show()

