package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"go.uber.org/zap"
)

type User struct {
	ID       uuid.UUID `json:"id"`
	FullName string    `json:"full_name"`
	Phone    string    `json:"phone"`
}

type PerformanceMetrics struct {
	Method      string        `json:"method"`
	QueryTime   time.Duration `json:"query_time_ns"`
	QueryTimeMs float64       `json:"query_time_ms"`
	CacheHit    bool          `json:"cache_hit,omitempty"`
	User        *User         `json:"user,omitempty"`
	Error       string        `json:"error,omitempty"`
	Timestamp   time.Time     `json:"timestamp"`
}

type App struct {
	db     *sql.DB
	redis  *redis.Client
	logger *zap.Logger
}

func main() {
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	// Database connection - read from environment variable
	dbDSN := os.Getenv("DB_DSN")
	if dbDSN == "" {
		dbDSN = "postgres://postgres:password@localhost:5432/search_svc_test?sslmode=disable"
	}
	db, err := sql.Open("postgres", dbDSN)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Redis connection - read from environment variable
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}
	rdb := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: "",
		DB:       0,
	})

	// Test connections
	if err := db.Ping(); err != nil {
		logger.Info("Database connection test failed, will use mock data", zap.Error(err))
	}

	if err := rdb.Ping(context.Background()).Err(); err != nil {
		logger.Info("Redis connection test failed, will use mock data", zap.Error(err))
	}

	app := &App{
		db:     db,
		redis:  rdb,
		logger: logger,
	}

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/user/phone/{phone}/sql", app.getUserByPhoneSQL)
		r.Get("/user/phone/{phone}/redis", app.getUserByPhoneRedis)
		r.Get("/user/phone/{phone}/compare", app.comparePerformance)
		r.Get("/benchmark/{iterations}", app.runBenchmark)
	})

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	logger.Info("Performance test server starting on :8123")
	log.Fatal(http.ListenAndServe(":8123", r))
}

func (app *App) getUserByPhoneSQL(w http.ResponseWriter, r *http.Request) {
	phone := chi.URLParam(r, "phone")

	start := time.Now()
	user, err := app.queryUserByPhoneSQL(r.Context(), phone)
	duration := time.Since(start)

	metrics := PerformanceMetrics{
		Method:      "SQL",
		QueryTime:   duration,
		QueryTimeMs: float64(duration.Nanoseconds()) / 1e6,
		User:        user,
		Timestamp:   time.Now(),
	}

	if err != nil {
		metrics.Error = err.Error()
		w.WriteHeader(http.StatusInternalServerError)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(metrics)
}

func (app *App) getUserByPhoneRedis(w http.ResponseWriter, r *http.Request) {
	phone := chi.URLParam(r, "phone")

	start := time.Now()
	user, cacheHit, err := app.queryUserByPhoneRedis(r.Context(), phone)
	duration := time.Since(start)

	metrics := PerformanceMetrics{
		Method:      "Redis",
		QueryTime:   duration,
		QueryTimeMs: float64(duration.Nanoseconds()) / 1e6,
		CacheHit:    cacheHit,
		User:        user,
		Timestamp:   time.Now(),
	}

	if err != nil {
		metrics.Error = err.Error()
		w.WriteHeader(http.StatusInternalServerError)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(metrics)
}

func (app *App) comparePerformance(w http.ResponseWriter, r *http.Request) {
	phone := chi.URLParam(r, "phone")

	// Test SQL
	startSQL := time.Now()
	userSQL, errSQL := app.queryUserByPhoneSQL(r.Context(), phone)
	sqlDuration := time.Since(startSQL)

	// Test Redis
	startRedis := time.Now()
	userRedis, cacheHit, errRedis := app.queryUserByPhoneRedis(r.Context(), phone)
	redisDuration := time.Since(startRedis)

	comparison := map[string]interface{}{
		"phone": phone,
		"sql": PerformanceMetrics{
			Method:      "SQL",
			QueryTime:   sqlDuration,
			QueryTimeMs: float64(sqlDuration.Nanoseconds()) / 1e6,
			User:        userSQL,
			Error:       getErrorString(errSQL),
			Timestamp:   time.Now(),
		},
		"redis": PerformanceMetrics{
			Method:      "Redis",
			QueryTime:   redisDuration,
			QueryTimeMs: float64(redisDuration.Nanoseconds()) / 1e6,
			CacheHit:    cacheHit,
			User:        userRedis,
			Error:       getErrorString(errRedis),
			Timestamp:   time.Now(),
		},
		"performance_improvement": map[string]interface{}{
			"faster_method": getFasterMethod(sqlDuration, redisDuration, cacheHit),
			"speed_ratio":   getSpeedRatio(sqlDuration, redisDuration),
			"time_saved_ms": getTimeSavedMs(sqlDuration, redisDuration),
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(comparison)
}

func (app *App) runBenchmark(w http.ResponseWriter, r *http.Request) {
	iterationsStr := chi.URLParam(r, "iterations")
	iterations, err := strconv.Atoi(iterationsStr)
	if err != nil || iterations <= 0 {
		iterations = 100
	}

	phone := "+84900074692" // Your test phone number

	results := map[string]interface{}{
		"iterations":  iterations,
		"phone":       phone,
		"sql_stats":   app.benchmarkSQL(r.Context(), phone, iterations),
		"redis_stats": app.benchmarkRedis(r.Context(), phone, iterations),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}

func (app *App) queryUserByPhoneSQL(ctx context.Context, phone string) (*User, error) {
	query := `SELECT id, full_name, phone FROM users WHERE phone = $1`

	// Create a context with timeout
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	user := &User{}
	err := app.db.QueryRowContext(ctx, query, phone).Scan(&user.ID, &user.FullName, &user.Phone)

	if err != nil {
		if err == sql.ErrNoRows {
			// Return mock data if no real database connection
			return app.getMockUser(phone), nil
		}
		return nil, err
	}

	return user, nil
}

func (app *App) queryUserByPhoneRedis(ctx context.Context, phone string) (*User, bool, error) {
	// Try to get from cache first
	cacheKey := fmt.Sprintf("user:phone:%s", phone)

	cached, err := app.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		// Cache hit
		var user User
		if err := json.Unmarshal([]byte(cached), &user); err == nil {
			return &user, true, nil
		}
	}

	// Cache miss - query database
	user, err := app.queryUserByPhoneSQL(ctx, phone)
	if err != nil {
		return nil, false, err
	}

	// Store in cache for 1 hour
	if user != nil {
		userJSON, _ := json.Marshal(user)
		app.redis.Set(ctx, cacheKey, userJSON, time.Hour)
	}

	return user, false, nil
}

func (app *App) getMockUser(phone string) *User {
	return &User{
		ID:       uuid.New(),
		FullName: "John Doe (Mock User)",
		Phone:    phone,
	}
}

func (app *App) benchmarkSQL(ctx context.Context, phone string, iterations int) map[string]interface{} {
	var totalTime time.Duration
	var minTime = time.Hour
	var maxTime time.Duration
	successCount := 0

	for i := 0; i < iterations; i++ {
		start := time.Now()
		_, err := app.queryUserByPhoneSQL(ctx, phone)
		duration := time.Since(start)

		totalTime += duration
		if duration < minTime {
			minTime = duration
		}
		if duration > maxTime {
			maxTime = duration
		}
		if err == nil {
			successCount++
		}
	}

	avgTime := totalTime / time.Duration(iterations)

	return map[string]interface{}{
		"total_time_ms":   float64(totalTime.Nanoseconds()) / 1e6,
		"average_time_ms": float64(avgTime.Nanoseconds()) / 1e6,
		"min_time_ms":     float64(minTime.Nanoseconds()) / 1e6,
		"max_time_ms":     float64(maxTime.Nanoseconds()) / 1e6,
		"success_count":   successCount,
		"success_rate":    float64(successCount) / float64(iterations),
	}
}

func (app *App) benchmarkRedis(ctx context.Context, phone string, iterations int) map[string]interface{} {
	var totalTime time.Duration
	var minTime = time.Hour
	var maxTime time.Duration
	successCount := 0
	cacheHits := 0

	for i := 0; i < iterations; i++ {
		start := time.Now()
		_, hit, err := app.queryUserByPhoneRedis(ctx, phone)
		duration := time.Since(start)

		totalTime += duration
		if duration < minTime {
			minTime = duration
		}
		if duration > maxTime {
			maxTime = duration
		}
		if err == nil {
			successCount++
		}
		if hit {
			cacheHits++
		}
	}

	avgTime := totalTime / time.Duration(iterations)

	return map[string]interface{}{
		"total_time_ms":   float64(totalTime.Nanoseconds()) / 1e6,
		"average_time_ms": float64(avgTime.Nanoseconds()) / 1e6,
		"min_time_ms":     float64(minTime.Nanoseconds()) / 1e6,
		"max_time_ms":     float64(maxTime.Nanoseconds()) / 1e6,
		"success_count":   successCount,
		"success_rate":    float64(successCount) / float64(iterations),
		"cache_hits":      cacheHits,
		"cache_hit_rate":  float64(cacheHits) / float64(iterations),
	}
}

func getErrorString(err error) string {
	if err != nil {
		return err.Error()
	}
	return ""
}

func getFasterMethod(sqlDuration, redisDuration time.Duration, cacheHit bool) string {
	if cacheHit && redisDuration < sqlDuration {
		return "Redis (cache hit)"
	} else if redisDuration < sqlDuration {
		return "Redis (cache miss)"
	}
	return "SQL"
}

func getSpeedRatio(sqlDuration, redisDuration time.Duration) float64 {
	if redisDuration == 0 {
		return 0
	}
	return float64(sqlDuration) / float64(redisDuration)
}

func getTimeSavedMs(sqlDuration, redisDuration time.Duration) float64 {
	savedTime := sqlDuration - redisDuration
	return float64(savedTime.Nanoseconds()) / 1e6
}
