# Redis vs SQL Performance Test

This is a simple Go application to test the performance difference between direct SQL queries and Redis caching for user lookup by phone number.

## Features

- **Direct SQL Query**: Queries the database directly using `SELECT * FROM users WHERE phone = '+84900074692'`
- **Redis Caching**: First checks Redis cache, falls back to SQL if cache miss, then stores result in Redis
- **Performance Comparison**: Side-by-side comparison of both methods
- **Benchmarking**: Run multiple iterations to get statistical performance data

## Setup

### Prerequisites

1. **PostgreSQL Database** (or the application will use mock data)
   - Default connection: `postgres://postgres:password@localhost:5432/search_svc_test?sslmode=disable`
   - Table structure should include: `users` table with `id`, `full_name`, `phone` columns

2. **Redis Server** (or the application will use mock data)
   - Default connection: `localhost:6379`

### Installation

```bash
cd performance-test
go mod tidy
go run main.go
```

The server will start on port `:8080`

## API Endpoints

### 1. Health Check
```bash
curl http://localhost:8080/health
```

### 2. SQL Direct Query
```bash
curl http://localhost:8080/api/v1/user/phone/+84900074692/sql
```

### 3. Redis Cached Query  
```bash
curl http://localhost:8080/api/v1/user/phone/+84900074692/redis
```

### 4. Performance Comparison
```bash
curl http://localhost:8080/api/v1/user/phone/+84900074692/compare
```

### 5. Benchmark (100 iterations)
```bash
curl http://localhost:8080/api/v1/benchmark/100
```

### 6. Custom Benchmark (custom iterations)
```bash
curl http://localhost:8080/api/v1/benchmark/1000
```

## Expected Results

- **First Redis call**: Similar to SQL (cache miss + database query + cache write)
- **Subsequent Redis calls**: Much faster (cache hit, no database query)
- **SQL calls**: Consistent but slower than Redis cache hits

## Configuration

Edit the connection strings in `main.go`:

```go
// Database connection
dbURL := "postgres://postgres:password@localhost:5432/search_svc_test?sslmode=disable"

// Redis connection  
rdb := redis.NewClient(&redis.Options{
    Addr:     "localhost:6379",
    Password: "",
    DB:       0,
})
```

## Sample Response

```json
{
  "phone": "+84900074692",
  "sql": {
    "method": "SQL",
    "query_time_ns": 2500000,
    "query_time_ms": 2.5,
    "user": {
      "id": "uuid-here",
      "full_name": "John Doe",
      "phone": "+84900074692"
    },
    "timestamp": "2024-01-01T12:00:00Z"
  },
  "redis": {
    "method": "Redis", 
    "query_time_ns": 500000,
    "query_time_ms": 0.5,
    "cache_hit": true,
    "user": {
      "id": "uuid-here", 
      "full_name": "John Doe",
      "phone": "+84900074692"
    },
    "timestamp": "2024-01-01T12:00:00Z"
  },
  "performance_improvement": {
    "faster_method": "Redis (cache hit)",
    "speed_ratio": 5.0,
    "time_saved_ms": 2.0
  }
}
```
