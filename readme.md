
# HTTP-based Key-Value Server

A multi-tier HTTP server with in-memory LRU caching and PostgreSQL.

## 🧩 System Architecture 

The system is organized into three main layers. Each client request flows sequentially through these components:

1. **HTTP Server** : Using the **net/http** package provided by the Go programming language, all user requests are handled through REST API endpoints.
   These endpoints support CRUD operations on key-value data, acting as the main interface between clients and the system.

2. **In-Memory Cache** : For fast storage and retrieval, this layer maintains recently accessed key-value pairs.
   It functions as a *lookaside cache*, reducing the need for frequent database queries and significantly improving response times.

3. **Database** : The **PostgreSQL** database layer provides durable and reliable storage for key-value data.
   All persistent writes are committed to this layer to ensure data integrity and recovery.

### **Architecture Diagram**
<img src="./kv_load_tester/images/system_architecture.png" alt="Architecture diagram" style="max-width:600px; width:50%; height:auto;" />

## 🎯 Implementation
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
| Parameter | Type     |
| :-------- | :------- |
| `key`      | `string` |

#### Get a key-value pair
```http
  DELETE /kv-delete/${key}
```
| Parameter | Type     | Description                       |
| :-------- | :------- | :-------------------------------- |
| `key`      | `string` | **Required**. Key of the key-value pair to delete |

## 📁 Project Structure
```bash
.
├── loadtest/                      # Loadtesting
├── .env                           # Environment configuration
├── server.go                      # HTTP server and route handlers
├── cache.go                       # LRU cache implementation
├── db.go                          # PostgreSQL database operations
├── docker-compose.yaml            # docker compose file for docker-postgres configuration
├── go.mod                         # Go module dependencies and module path
├── main.go                        # Application entry point
├── Makefile                       # Makefile to build the project
└── server.go                      # HTTP server and route handlers
```

## 🛠️ Setup

### Prerequisites
Make sure the following are installed on your system:
- **Go**
- **Docker**
- **Make**

### Steps to run the project

1. **Clone the repository**
   ```bash
   git clone https://github.com/Mayur1011/DECS_Project.git
   cd DECS_Project/kv_load_tester
2. **Build and start the server**
   ```
   make build
   ```
   This will build the Go binaries and start the server inside a Docker container.
3. **Load Testing**
   - A load testing program is available in the loadtest/ directory.
   - Run it with appropriate flags to simulate concurrent client requests:
   ```
   go run loadtest/main.go -flags
   ```
