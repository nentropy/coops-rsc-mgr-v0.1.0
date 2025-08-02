#!/bin/bash

# Coopers MVP Analysis Script
# Triggers system analysis and manages analysis reports

set -e

# Configuration
API_BASE_URL="${API_BASE_URL:-http://localhost:8000}"
ANALYSIS_DIR="./analysis"
REPORTS_TO_KEEP="${REPORTS_TO_KEEP:-10}"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Logging functions
log_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

log_debug() {
    echo -e "${BLUE}[DEBUG]${NC} $1"
}

# Check if required tools are available
check_tools() {
    if ! command -v curl &> /dev/null; then
        log_error "curl is required but not installed"
        exit 1
    fi
    
    if ! command -v jq &> /dev/null; then
        log_warn "jq not found - JSON output will not be formatted"
    fi
}

# Check if server is running
check_server() {
    log_info "Checking if server is running at $API_BASE_URL..."
    
    if ! curl -s -f "$API_BASE_URL/health" > /dev/null 2>&1; then
        log_error "Server is not running or not accessible at $API_BASE_URL"
        log_info "Please start the server first using: ./scripts/run-local.sh"
        exit 1
    fi
    
    log_info "Server is running"
}

# Trigger analysis
trigger_analysis() {
    log_info "Triggering system analysis..."
    
    response=$(curl -s -w "\n%{http_code}" -X POST "$API_BASE_URL/api/v1/analysis" \
        -H "Content-Type: application/json")
    
    # Extract HTTP status code
    http_code=$(echo "$response" | tail -n1)
    body=$(echo "$response" | head -n -1)
    
    if [ "$http_code" -eq 202 ]; then
        log_info "Analysis triggered successfully"
        
        if command -v jq &> /dev/null; then
            trace_id=$(echo "$body" | jq -r '.trace_id // "unknown"')
            log_info "Trace ID: $trace_id"
        fi
        
        return 0
    else
        log_error "Failed to trigger analysis (HTTP $http_code)"
        echo "$body"
        return 1
    fi
}

# Wait for analysis completion
wait_for_analysis() {
    local timeout=${1:-300}  # 5 minutes default
    local start_time=$(date +%s)
    
    log_info "Waiting for analysis to complete (timeout: ${timeout}s)..."
    
    while true; do
        current_time=$(date +%s)
        elapsed=$((current_time - start_time))
        
        if [ $elapsed -gt $timeout ]; then
            log_warn "Analysis wait timeout reached"
            return 1
        fi
        
        # Check if new analysis files were created
        latest_file=$(find "$ANALYSIS_DIR" -name "*.json" -type f -printf '%T@ %p\n' 2>/dev/null | sort -n | tail -1 | cut -d' ' -f2-)
        
        if [ ! -z "$latest_file" ]; then
            file_time=$(stat -c %Y "$latest_file" 2>/dev/null || echo 0)
            if [ $file_time -gt $start_time ]; then
                log_info "Analysis completed: $latest_file"
                return 0
            fi
        fi
        
        echo -n "."
        sleep 5
    done
}

# List analysis reports
list_reports() {
    log_info "Analysis reports in $ANALYSIS_DIR:"
    
    if [ ! -d "$ANALYSIS_DIR" ]; then
        log_warn "Analysis directory does not exist"
        return 1
    fi
    
    reports=$(find "$ANALYSIS_DIR" -name "*.json" -type f | sort -r)
    
    if [ -z "$reports" ]; then
        log_info "No analysis reports found"
        return 0
    fi
    
    echo
    printf "%-25s %-15s %-10s %s\n" "TIMESTAMP" "SIZE" "VERSION" "FILE"
    printf "%-25s %-15s %-10s %s\n" "-------------------------" "---------------" "----------" "----------------------------------------"
    
    while IFS= read -r file; do
        if [ -f "$file" ]; then
            size=$(du -h "$file" | cut -f1)
            timestamp=$(basename "$file" | cut -d'-' -f1-2 | tr '-' ' ')
            
            # Extract version from JSON if jq is available
            version="unknown"
            if command -v jq &> /dev/null; then
                version=$(jq -r '.version // "unknown"' "$file" 2>/dev/null)
            fi
            
            printf "%-25s %-15s %-10s %s\n" "$timestamp" "$size" "$version" "$(basename "$file")"
        fi
    done <<< "$reports"
    echo
}

# Show analysis report
show_report() {
    local file="$1"
    
    if [ -z "$file" ]; then
        # Show latest report
        file=$(find "$ANALYSIS_DIR" -name "*.json" -type f | sort -r | head -1)
        
        if [ -z "$file" ]; then
            log_error "No analysis reports found"
            return 1
        fi
        
        log_info "Showing latest report: $(basename "$file")"
    else
        # Check if file exists
        if [ ! -f "$file" ]; then
            # Try to find file in analysis directory
            full_path="$ANALYSIS_DIR/$file"
            if [ ! -f "$full_path" ]; then
                log_error "Report file not found: $file"
                return 1
            fi
            file="$full_path"
        fi
    fi
    
    echo
    log_info "Analysis Report: $(basename "$file")"
    echo "=============================================="
    
    if command -v jq &> /dev/null; then
        # Pretty print with jq
        jq '.' "$file"
    else
        # Plain cat
        cat "$file"
    fi
}

# Extract recommendations from report
show_recommendations() {
    local file="$1"
    
    if [ -z "$file" ]; then
        file=$(find "$ANALYSIS_DIR" -name "*.json" -type f | sort -r | head -1)
    fi
    
    if [ -z "$file" ] || [ ! -f "$file" ]; then
        log_error "No analysis reports found"
        return 1
    fi
    
    echo
    log_info "Recommendations from: $(basename "$file")"
    echo "=============================================="
    
    if command -v jq &> /dev/null; then
        jq -r '.recommendations[]? | "• [\(.priority | ascii_upcase)] \(.description)"' "$file"
    else
        log_warn "jq not available - showing raw JSON"
        cat "$file"
    fi
}

# Clean old reports
clean_reports() {
    local keep=${1:-$REPORTS_TO_KEEP}
    
    log_info "Cleaning old analysis reports (keeping $keep most recent)..."
    
    if [ ! -d "$ANALYSIS_DIR" ]; then
        log_warn "Analysis directory does not exist"
        return 0
    fi
    
    reports=$(find "$ANALYSIS_DIR" -name "*.json" -type f | sort -r)
    count=$(echo "$reports" | wc -l)
    
    if [ $count -le $keep ]; then
        log_info "No cleanup needed ($count reports, keeping $keep)"
        return 0
    fi
    
    to_delete=$(echo "$reports" | tail -n +$((keep + 1)))
    deleted=0
    
    while IFS= read -r file; do
        if [ -f "$file" ]; then
            rm "$file"
            log_debug "Deleted: $(basename "$file")"
            deleted=$((deleted + 1))
        fi
    done <<< "$to_delete"
    
    log_info "Cleaned up $deleted old reports"
}

# Get system status
get_status() {
    log_info "Getting system status..."
    
    # Health check
    echo "Health Status:"
    if command -v jq &> /dev/null; then
        curl -s "$API_BASE_URL/health" | jq '.'
    else
        curl -s "$API_BASE_URL/health"
    fi
    
    echo
    echo "Readiness Status:"
    if command -v jq &> /dev/null; then
        curl -s "$API_BASE_URL/health/ready" | jq '.'
    else
        curl -s "$API_BASE_URL/health/ready"
    fi
    
    echo
    echo "Resources Summary:"
    if command -v jq &> /dev/null; then
        curl -s "$API_BASE_URL/api/v1/resources" | jq '.total, .resources[] | select(.status) | {id, name, type, status}'
    else
        curl -s "$API_BASE_URL/api/v1/resources"
    fi
}

# Show help
show_help() {
    echo "Coopers MVP Analysis Script"
    echo
    echo "Usage: $0 [COMMAND] [OPTIONS]"
    echo
    echo "Commands:"
    echo "  trigger          Trigger a new analysis"
    echo "  wait             Trigger analysis and wait for completion"
    echo "  list             List all analysis reports"
    echo "  show [FILE]      Show analysis report (latest if no file specified)"
    echo "  recommendations  Show recommendations from latest report"
    echo "  clean [N]        Clean old reports (keep N most recent, default: $REPORTS_TO_KEEP)"
    echo "  status           Show system status"
    echo "  help             Show this help message"
    echo
    echo "Options:"
    echo "  --url URL        Set API base URL (default: $API_BASE_URL)"
    echo "  --timeout SEC    Set timeout for wait command (default: 300)"
    echo
    echo "Examples:"
    echo "  $0 trigger                    # Trigger analysis"
    echo "  $0 wait --timeout 600         # Trigger and wait up to 10 minutes"
    echo "  $0 show                       # Show latest report"
    echo "  $0 show report.json           # Show specific report"
    echo "  $0 clean 5                    # Keep only 5 most recent reports"
}

# Main function
main() {
    local command="$1"
    shift || true
    
    # Parse global options
    while [[ $# -gt 0 ]]; do
        case $1 in
            --url)
                API_BASE_URL="$2"
                shift 2
                ;;
            --timeout)
                TIMEOUT="$2"
                shift 2
                ;;
            --help)
                show_help
                exit 0
                ;;
            *)
                break
                ;;
        esac
    done
    
    # Create analysis directory if it doesn't exist
    mkdir -p "$ANALYSIS_DIR"
    
    # Execute command
    case "$command" in
        trigger)
            check_tools
            check_server
            trigger_analysis
            ;;
        wait)
            check_tools
            check_server
            trigger_analysis
            wait_for_analysis "${TIMEOUT:-300}"
            ;;
        list)
            list_reports
            ;;
        show)
            show_report "$1"
            ;;
        recommendations)
            show_recommendations "$1"
            ;;
        clean)
            clean_reports "$1"
            ;;
        status)
            check_tools
            check_server
            get_status
            ;;
        help|--help)
            show_help
            ;;
        "")
            log_error "No command specified"
            show_help
            exit 1
            ;;
        *)
            log_error "Unknown command: $command"
            show_help
            exit 1
            ;;
    esac
}

# Run main function with all arguments
main "$@"
