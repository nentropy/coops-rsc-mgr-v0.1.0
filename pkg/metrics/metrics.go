package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
)

// Define all metrics as package variables for global access
var (
	// RequestsTotal counts the total number of HTTP requests
	RequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "coopers_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "endpoint", "status"},
	)
	
	// AllocationDuration tracks time spent on resource allocation operations
	AllocationDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "coopers_allocation_duration_seconds",
			Help:    "Time spent on resource allocation operations",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"resource_type"},
	)
	
	// ResourcesAvailable tracks the number of available resources by type
	ResourcesAvailable = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "coopers_resources_available",
			Help: "Number of available resources by type",
		},
		[]string{"type"},
	)
	
	// ResourcesTotal tracks the total number of resources by type and status
	ResourcesTotal = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "coopers_resources_total",
			Help: "Total number of resources by type and status",
		},
		[]string{"type", "status"},
	)
	
	// AllocationsActive tracks the number of active allocations
	AllocationsActive = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "coopers_allocations_active",
			Help: "Number of active allocations by resource type",
		},
		[]string{"resource_type"},
	)
	
	// AllocationErrors counts allocation errors by type
	AllocationErrors = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "coopers_allocation_errors_total",
			Help: "Total number of allocation errors by error type",
		},
		[]string{"error_type"},
	)
	
	// SystemUptime tracks system uptime
	SystemUptime = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "coopers_system_uptime_seconds",
			Help: "System uptime in seconds",
		},
		[]string{"version"},
	)
)

// Collector provides methods to collect and update metrics
type Collector struct {
	startTime int64
}

// NewCollector creates a new metrics collector
func NewCollector() *Collector {
	return &Collector{
		startTime: 0, // Will be set when server starts
	}
}

// RecordAllocationSuccess records a successful allocation
func (c *Collector) RecordAllocationSuccess(resourceType string, duration float64) {
	AllocationDuration.WithLabelValues(resourceType).Observe(duration)
}

// RecordAllocationError records an allocation error
func (c *Collector) RecordAllocationError(errorType string) {
	AllocationErrors.WithLabelValues(errorType).Inc()
}

// UpdateResourceMetrics updates resource availability metrics
func (c *Collector) UpdateResourceMetrics(resourceType, status string, count int) {
	ResourcesTotal.WithLabelValues(resourceType, status).Set(float64(count))
	
	if status == "available" {
		ResourcesAvailable.WithLabelValues(resourceType).Set(float64(count))
	}
}

// UpdateAllocationMetrics updates allocation metrics
func (c *Collector) UpdateAllocationMetrics(resourceType string, activeCount int) {
	AllocationsActive.WithLabelValues(resourceType).Set(float64(activeCount))
}

// UpdateSystemUptime updates the system uptime metric
func (c *Collector) UpdateSystemUptime(version string, uptimeSeconds float64) {
	SystemUptime.WithLabelValues(version).Set(uptimeSeconds)
}

// init function to register metrics (called automatically when package is imported)
func init() {
	// Metrics are registered in main.go to avoid double registration
}
