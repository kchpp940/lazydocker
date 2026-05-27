#!/usr/bin/env bash

set -e

export GOFLAGS=-mod=vendor

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

TEST_PKGS=()
FAILED_PKGS=()
COVERAGE_FILE="coverage.txt"

log_info() {
    echo -e "${YELLOW}INFO: $1${NC}"
}

log_success() {
    echo -e "${GREEN}SUCCESS: $1${NC}"
}

log_error() {
    echo -e "${RED}ERROR: $1${NC}"
}

collect_packages() {
    log_info "Collecting packages to test..."
    while IFS= read -r -d '' dir; do
        if ls "$dir"/*.go &> /dev/null; then
            TEST_PKGS+=("$dir")
        fi
    done < <(find ./* -maxdepth 10 ! -path "./vendor*" ! -path "./.git*" ! -path "./scripts*" -type d -print0)
    log_info "Found ${#TEST_PKGS[@]} packages"
}

run_tests() {
    log_info "Starting test execution..."
    echo "" > "$COVERAGE_FILE"

    local test_cmd="go test"
    if command -v gotest &> /dev/null; then
        test_cmd="gotest"
    fi

    for pkg in "${TEST_PKGS[@]}"; do
        pkg_display=${pkg#./}
        log_info "Testing $pkg_display"
        
        if output=$($test_cmd -race -coverprofile=profile.out -covermode=atomic "$pkg" 2>&1); then
            log_success "$pkg_display PASSED"
            if [ -f profile.out ]; then
                tail -n +2 profile.out >> "$COVERAGE_FILE"
                rm profile.out
            fi
        else
            log_error "$pkg_display FAILED"
            echo "$output"
            echo ""
            FAILED_PKGS+=("$pkg")
        fi
    done
}

print_summary() {
    echo ""
    echo "=========================================="
    echo "TEST SUMMARY"
    echo "=========================================="
    echo "Total packages: ${#TEST_PKGS[@]}"
    
    local passed=$(( ${#TEST_PKGS[@]} - ${#FAILED_PKGS[@]} ))
    echo "Passed:         $passed"
    echo "Failed:         ${#FAILED_PKGS[@]}"
    
    if [ ${#FAILED_PKGS[@]} -gt 0 ]; then
        echo ""
        log_error "Failed packages:"
        for pkg in "${FAILED_PKGS[@]}"; do
            echo "  - ${pkg#./}"
        done
        echo ""
        log_error "Run the following command to rerun failed tests:"
        for pkg in "${FAILED_PKGS[@]}"; do
            echo "  go test -v $pkg"
        done
        exit 1
    else
        echo ""
        log_success "All tests passed!"
        exit 0
    fi
}

main() {
    collect_packages
    run_tests
    print_summary
}

main
