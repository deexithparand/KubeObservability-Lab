package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// These are the metrics Prometheus will scrape from this service.
// Think of them like counters and timers you check on a dashboard.
var (
	requestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests received",
		},
		[]string{"path", "status"},
	)

	requestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "How long each request took (in seconds)",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"path"},
	)
)

func init() {
	prometheus.MustRegister(requestsTotal)
	prometheus.MustRegister(requestDuration)
}

func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/healthz", healthHandler)
	http.HandleFunc("/roll", rollHandler)
	http.Handle("/metrics", promhttp.Handler()) // Prometheus scrapes this

	fmt.Println("Server starting on :8080")
	http.ListenAndServe(":8080", nil)
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	fmt.Fprintf(w, "Hello from KubeObservability-Lab!\n")

	requestsTotal.WithLabelValues("/", "200").Inc()
	requestDuration.WithLabelValues("/").Observe(time.Since(start).Seconds())
}

// /healthz is what Kubernetes calls to know if the pod is alive
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "ok\n")
}

// /roll simulates random latency and occasional errors — good for testing dashboards
func rollHandler(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	// sleep between 10ms and 300ms to simulate real work
	delay := time.Duration(rand.Intn(290)+10) * time.Millisecond
	time.Sleep(delay)

	// 10% chance of returning a 500 error — to show error rate on Grafana
	if rand.Intn(10) == 0 {
		http.Error(w, "something went wrong", http.StatusInternalServerError)
		requestsTotal.WithLabelValues("/roll", "500").Inc()
		requestDuration.WithLabelValues("/roll").Observe(time.Since(start).Seconds())
		return
	}

	fmt.Fprintf(w, "You rolled a %d!\n", rand.Intn(6)+1)
	requestsTotal.WithLabelValues("/roll", "200").Inc()
	requestDuration.WithLabelValues("/roll").Observe(time.Since(start).Seconds())
}
