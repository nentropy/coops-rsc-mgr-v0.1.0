#!/bin/bash

# Coopers MVP Local Development Script
# Runs the application locally with development configuration

set -e

# Configuration
APP_NAME="coopers-mvp"
CONFIG_FILE="configs/local.yaml"
LOG_LEVEL="debug"
PORT="8000"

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

# Check if Go is installed
check_go() {
    if ! command -v go &> /dev/null; then
        log_error "Go is not installed or not in PATH"
        exit 1
    fi
    
    GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
    log_info "Using Go version: $GO_VERSION"
}

# Check if port is available
check_port() {
    if lsof -Pi :$PORT -sTCP:LISTEN -t >/dev/null 2>&1; then
        log_warn "Port $PORT is already in use"
        
        # Try to find the process using the port
        PID=$(lsof -Pi :$PORT -sTCP:LISTEN -t)
        if [ ! -z "$PID" ]; then
            PROCESS=$(ps -p $PID -o comm= 2>/dev/null || echo "unknown")
            log_warn "Process using port $PORT: $PROCESS (PID: $PID)"
            
            read -p "Kill the process and continue? (y/N): " -n 1 -r
            echo
            if [[ $REPLY =~ ^[Yy]$ ]]; then
                kill -9 $PID
                log_info "Process killed"
                sleep 2
            else
                log_error "Cannot start server while port is in use"
                exit 1
            fi
        fi
    fi
}

# Set up environment variables
setup_env() {
    log_info "Setting up environment variables..."
    
    export ENVIRONMENT="development"
    export LOG_LEVEL="$LOG_LEVEL"
    export PORT="$PORT"
    
    # Check for OpenAI API key
    if [ -z "$OPENAI_API_KEY" ]; then
        log_warn "OPENAI_API_KEY not set - analysis features will be disabled"
        log_info "To enable analysis, set: export OPENAI_API_KEY=your_api_key"
    else
        log_info "OpenAI API key found - analysis features enabled"
    fi
    
    # Set other development-specific variables
    export ANALYSIS_ENABLED="true"
    export ANALYSIS_INTERVAL="30m"
    export METRICS_ENABLED="true"
}

# Create necessary directories
setup_directories() {
    log_info "Creating necessary directories..."
    
    mkdir -p analysis
    mkdir -p logs
    mkdir -p configs
    
    # Create local config if it doesn't exist
    if [ ! -f "$CONFIG_FILE" ]; then
        log_warn "Local config file not found, using default configuration"
    fi
}

# Download dependencies
download_deps() {
    log_info "Downloading Go dependencies..."
    go mod download
}

# Build the application for development
build_dev() {
    log_info "Building application for development..."
    go build -race -o "./bin/$APP_NAME" ./cmd/server
    
    if [ $? -ne 0 ]; then
        log_error "Build failed"
        exit 1
    fi
    
    log_info "Build completed successfully"
}

# Run the application
run_app() {
    log_info "Starting $APP_NAME in development mode..."
    log_info "Server will be available at: http://localhost:$PORT"
    log_info "Health check: http://localhost:$PORT/health"
    log_info "Metrics: http://localhost:$PORT/metrics"
    log_info "API documentation: http://localhost:$PORT/api/v1"
    echo
    log_info "Press Ctrl+C to stop the server"
    echo
    
    # Run with race detection and verbose logging
    exec go run -race ./cmd/server
}

# Run with hot reload (if air is available)
run_with_reload() {
    if command -v air &> /dev/null; then
        log_info "Using air for hot reload..."
        
        # Create air config if it doesn't exist
        if [ ! -f ".air.toml" ]; then
            log_info "Creating air configuration..."
            cat > .air.toml << 'EOF'
root = "."
testdata_dir = "testdata"
tmp_dir = "tmp"

[build]
  args_bin = []
  bin = "./tmp/main"
  cmd = "go build -o ./tmp/main ./cmd/server"
  delay = 1000
  exclude_dir = ["assets", "tmp", "vendor", "testdata", "build", "analysis"]
  exclude_file = []
  exclude_regex = ["_test.go"]
  exclude_unchanged = false
  follow_symlink = false
  full_bin = ""
  include_dir = []
  include_ext = ["go", "tpl", "tmpl", "html", "yaml", "yml"]
  kill_delay = "0s"
  log = "build-errors.log"
  send_interrupt = false
  stop_on_root = false

[color]
  app = ""
  build = "yellow"
  main = "magenta"
  runner = "green"
  watcher = "cyan"

[log]
  time = false

[misc]
  clean_on_exit = false

[screen]
  clear_on_rebuild = false
EOF
        fi
        
        exec air
    else
        log_warn "Air not found, running without hot reload"
        log_info "To enable hot reload, install air: go install github.com/cosmtrek/air@latest"
        run_app
    fi
}

# Show helpful information
show_info() {
    echo
    log_info "Development server started successfully!"
    echo
    echo "Available endpoints:"
    echo "  Health check:     http://localhost:$PORT/health"
    echo "  Readiness check:  http://localhost:$PORT/health/ready"
    echo "  Metrics:          http://localhost:$PORT/metrics"
    echo "  Resources API:    http://localhost:$PORT/api/v1/resources"
    echo "  Allocations API:  http://localhost:$PORT/api/v1/allocations"
    echo "  Analysis API:     http://localhost:$PORT/api/v1/analysis"
    echo
    echo "Example commands:"
    echo "  # Create a resource"
    echo "  curl -X POST http://localhost:$PORT/api/v1/resources \\"
    echo "    -H 'Content-Type: application/json' \\"
    echo "    -d '{\"id\":\"cpu001\",\"name\":\"test-cpu\",\"type\":\"cpu\",\"capacity\":8,\"unit\":\"cores\"}'"
    echo
    echo "  # List resources"
    echo "  curl http://localhost:$PORT/api/v1/resources"
    echo
    echo "  # Trigger analysis"
    echo "  curl -X POST http://localhost:$PORT/api/v1/analysis"
    echo
}

# Cleanup function
cleanup() {
    log_info "Shutting down development server..."
    # Kill any background processes if needed
    exit 0
}

# Set trap for cleanup
trap cleanup SIGINT SIGTERM

# Main function
main() {
    log_info "Starting $APP_NAME development environment"
    
    # Parse command line arguments
    HOT_RELOAD=false
    BUILD_ONLY=false
    
    while [[ $# -gt 0 ]]; do
        case $1 in
            --hot-reload)
                HOT_RELOAD=true
                shift
                ;;
            --build-only)
                BUILD_ONLY=true
                shift
                ;;
            --port)
                PORT="$2"
                shift 2
                ;;
            --log-level)
                LOG_LEVEL="$2"
                shift 2
                ;;
            --help)
                echo "Usage: $0 [OPTIONS]"
                echo "Options:"
                echo "  --hot-reload     Enable hot reload with air"
                echo "  --build-only     Only build, don't run"
                echo "  --port PORT      Set port (default: 8000)"
                echo "  --log-level LVL  Set log level (default: debug)"
                echo "  --help           Show this help message"
                exit 0
                ;;
            *)
                log_error "Unknown option: $1"
                exit 1
                ;;
        esac
    done
    
    # Execute setup steps
    check_go
    setup_env
    setup_directories
    download_deps
    
    if [ "$BUILD_ONLY" = true ]; then
        build_dev
        log_info "Build completed. Binary available at: ./bin/$APP_NAME"
        exit 0
    fi
    
    check_port
    
    # Show info first
    show_info
    
    # Run the application
    if [ "$HOT_RELOAD" = true ]; then
        run_with_reload
    else
        run_app
    fi
}

# Run main function with all arguments
main "$@"
