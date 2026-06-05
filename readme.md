
# HTTP-based Key-Value Server

A scalable and high-performance, distributed key-value storage system featuring a custom Load Balancer with Consistent Hashing, In-Memory LRU caching, and PostgreSQL persistence.


## System Architecture

The ecosystem operates as a distributed client-server model organized into four main layers ensuring horizontal scalability, high cache-hit ratios, and robust fail-protection.

1. **Load Balancer (API Gateway) & Consistent Hashing**:
   A custom reverse-proxy load balancer acts as the central entry point for all client requests. It implements **Consistent Hashing** to deterministically route requests for specific keys to the same backend server. This maximizes cache efficiency and ensures evenly distributed load.

2. **Distributed HTTP Backend Servers**:
   A fleet of Go-based HTTP servers process CRUD operations across REST API endpoints. The system can be horizontally scaled just by spinning up additional backend containers.

3. **In-Memory Cache (LRU)**:
   Each backend instance maintains a local, thread-safe *lookaside cache* using a doubly-linked list & hash map with a **Least Recently Used (LRU)** eviction policy. Synchronized with `sync.RWMutex`, this cache drastically reduces database query overhead.

4. **Persistent Database Layer (PostgreSQL)**:
   All persistent writes (POST, DELETE) are committed to a shared PostgreSQL database using Go's `database/sql` driver (`github.com/lib/pq`) ensuring strong data consistency, integrity, and durability across the system.

### **Architecture Diagram**
<img src="./kv_load_tester/images/system_architecture.png" alt="Architecture diagram" style="max-width:600px; width:50%; height:auto;" />

## Key Features
- **Consistent Hashing**: Reduces cache misses drastically by keeping operations on the same keys routed to the same nodes.
- **Concurrent-Safe LRU Cache**: Implements custom-built caching capable of safely handling highly concurrent reads and writes.
- **Integrated Load Testing Suite**: Includes `k6` scripts, Bash IO/CPU trackers, and Go concurrency testers to extensively benchmark latency, throughput, and sub-component utilization.
- **Fully Dockerized ecosystem**: Automated orchestration (Load Balancer, Web Nodes, Postgres Database) via `docker-compose`.

## Implementation
- The system follows a **client–server architecture**, where each incoming request is routed to the appropriate service for processing.

- Cache Layer
The cache is implemented in **Go** using a combination of a **doubly linked list** and a **hash map**, enabling efficient insertions, lookups, and evictions based on the **Least Recently Used (LRU)** eviction policy.
Synchronization is managed using **read–write locks (sync.RWMutex)** to ensure thread safety during concurrent cache operations.

-  Database Layer
For persistent storage, the system uses **Go's `database/sql` library** with the **PostgreSQL driver** (`github.com/lib/pq`).
This provides reliable database connectivity and supports safe concurrent access for all CRUD operations.


#### **APIs**
#### Get a value corresponding to a key
```http
  GET /kv-get/${key}
```
| Parameter | Type     | Description                       |
| :-------- | :------- | :-------------------------------- |
| `key`      | `string` | **Required**. Key of the key-value pair to fetch |

#### Insert a key-value pair
```http
  POST /kv-post
```
| Parameter | Type     | Description
| :-------- | :------- | :-----------
| `key`     | `string` | **Required**. Indentifier for the value
| `value`   | `string` | **Required**. Data you wish to store

#### Get a key-value pair
```http
  DELETE /kv-delete/${key}
```
| Parameter | Type     | Description                       |
| :-------- | :------- | :-------------------------------- |
| `key`      | `string` | **Required**. Key of the key-value pair to delete |

## Project Structure
```bash
.
├── kv_load_tester/
│   ├── cmd/
│   │   ├── client/            # Client entrypoint and simulators
│   │   ├── loadbalancer/      # Request routing and reverse proxies
│   │   └── server/            # HTTP server node entrypoints
│   ├── internal/
│   │   ├── cache/             # Custom thread-safe LRU cache
│   │   ├── consistenthashing/ # Hash ring for server routing
│   │   ├── database/          # PostgreSQL driver wrappers
│   │   └── loadbalancer/      # Core balancing logical engine
│   ├── loadtest/              # Scripts (Go, k6, bash) to hammer the system
│   ├── .env                   # Environment properties (DB, caching thresholds)
│   ├── docker-compose.yaml    # Spins up DB, Load Balancer, and Server cluster
│   ├── Makefile               # Build instructions and shortcuts
│   └── go.mod                 # Dependencies
```

## Setup

### Prerequisites
Make sure the following are installed on your system:
- **Go (1.20+)**
- **Docker & Docker compose**
- **Make**
