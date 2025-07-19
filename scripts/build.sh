#!/bin/bash

# Coopres MVP Build Script
# Builds the application binary with proper versioning and optimization

set -e

# Configuration
APP_NAME="coopres-mvp"
BUILD_DIR="./build"
VERSION=${VERSION:-"1.0.0"}
GIT_COMMIT=${GIT_COMMIT:-$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")}
BUILD_TIME=$(date -u '+%Y-%m-%dT%H:%M:%SZ')

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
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

# Check if Go is installed
check_go() {
    if ! command -v go &> /dev/null; then
        log_error "Go is not installed or not in PATH"
        exit 1
    fi
    
    GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
    log_info "Using Go version: $GO_VERSION"
}

# Check if required tools are available
check_tools() {
    log_info "Checking required tools..."
    
    if ! command -v git &> /dev/null; then
        log_warn "Git is not installed - using 'unknown' for commit hash"
    fi
}

# Clean previous builds
clean() {
    log_info "Cleaning previous builds..."
    rm -rf "$BUILD_DIR"
    mkdir -p "$BUILD_DIR"
}

# Download dependencies
download_deps() {
    log_info "Downloading Go dependencies..."
    go mod download
    go mod verify
}

# Run tests
run_tests() {
    log_info "Running tests..."
    go test -v ./...
}

# Run linting (if golangci-lint is available)
run_lint() {
    if command -v golangci-lint &> /dev/null; then
        log_info "Running linting..."
        golangci-lint run
    else
        log_warn "golangci-lint not found, skipping linting"
    fi
}

# Build the application
build() {
    log_info "Building $APP_NAME..."
    
    # Build flags for optimization and versioning
    LDFLAGS="-s -w"
    LDFLAGS="$LDFLAGS -X main.Version=$VERSION"
    LDFLAGS="$LDFLAGS -X main.GitCommit=$GIT_COMMIT"
    LDFLAGS="$LDFLAGS -X main.BuildTime=$BUILD_TIME"
    
    # Build for current platform
    log_info "Building for current platform..."
    CGO_ENABLED=0 go build \
        -ldflags "$LDFLAGS" \
        -o "$BUILD_DIR/$APP_NAME" \
        ./cmd/server
    
    # Make binary executable
    chmod +x "$BUILD_DIR/$APP_NAME"
    
    # Show binary info
    BINARY_SIZE=$(du -h "$BUILD_DIR/$APP_NAME" | cut -f1)
    log_info "Binary created: $BUILD_DIR/$APP_NAME ($BINARY_SIZE)"
}

# Build for multiple platforms
build_multi() {
    log_info "Building for multiple platforms..."
    
    PLATFORMS=(
        "linux/amd64"
        "linux/arm64"
        "darwin/amd64"
        "darwin/arm64"
        "windows/amd64"
    )
    
    for platform in "${PLATFORMS[@]}"; do
        IFS='/' read -ra ADDR <<< "$platform"
        GOOS=${ADDR[0]}
        GOARCH=${ADDR[1]}
        
        output_name="$BUILD_DIR/${APP_NAME}-${GOOS}-${GOARCH}"
        if [ "$GOOS" = "windows" ]; then
            output_name+='.exe'
        fi
        
        log_info "Building for $GOOS/$GOARCH..."
        
        CGO_ENABLED=0 GOOS=$GOOS GOARCH=$GOARCH go build \
            -ldflags "$LDFLAGS" \
            -o "$output_name" \
            ./cmd/server
        
        if [ $? -ne 0 ]; then
            log_error "Failed to build for $GOOS/$GOARCH"
            exit 1
        fi
    done
}

# Create build info file
create_build_info() {
    log_info "Creating build info..."
    
    cat > "$BUILD_DIR/build-info.json" << EOF
{
    "app_name": "$APP_NAME",
    "version": "$VERSION",
    "git_commit": "$GIT_COMMIT",
    "build_time": "$BUILD_TIME",
    "go_version": "$(go version | awk '{print $3}')",
    "platform": "$(go env GOOS)/$(go env GOARCH)"
}
EOF
}

# Main function
main() {
    log_info "Starting build process for $APP_NAME v$VERSION"
    
    # Parse command line arguments
    MULTI_PLATFORM=false
    RUN_TESTS=true
    RUN_LINT=false
    
    while [[ $# -gt 0 ]]; do
        case $1 in
            --multi-platform)
                MULTI_PLATFORM=true
                shift
                ;;
            --no-tests)
                RUN_TESTS=false
                shift
                ;;
            --lint)
                RUN_LINT=true
                shift
                ;;
            --help)
                echo "Usage: $0 [OPTIONS]"
                echo "Options:"
                echo "  --multi-platform  Build for multiple platforms"
                echo "  --no-tests       Skip running tests"
                echo "  --lint          Run linting"
                echo "  --help          Show this help message"
                exit 0
                ;;
            *)
                log_error "Unknown option: $1"
                exit 1
                ;;
        esac
    done
    
    # Execute build steps
    check_go
    check_tools
    clean
    download_deps
    
    if [ "$RUN_TESTS" = true ]; then
        run_tests
    fi
    
    if [ "$RUN_LINT" = true ]; then
        run_lint
    fi
    
    if [ "$MULTI_PLATFORM" = true ]; then
        build_multi
    else
        build
    fi
    
    create_build_info
    
    log_info "Build completed successfully!"
    log_info "Artifacts created in: $BUILD_DIR"
    ls -la "$BUILD_DIR"
}

# Run main function with all arguments
main "$@"
