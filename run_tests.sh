#!/bin/bash

echo "==================================="
echo "TestContainers Integration Test Run"
echo "==================================="
echo "Date: $(date)"
echo "Go Version: $(go version)"
echo ""

echo "Checking Docker status..."
if ! docker ps > /dev/null 2>&1; then
    echo "❌ Docker is not running. Please start Docker Desktop first."
    echo ""
    echo "To start Docker:"
    echo "1. Open Docker Desktop application"
    echo "2. Wait for Docker to start completely"
    echo "3. Run this script again"
    exit 1
fi

echo "✅ Docker is running"
echo ""

echo "Running integration tests with TestContainers..."
echo "================================================"

# Run tests with verbose output
go test ./repository -v

echo ""
echo "================================================"
echo "Test execution completed!"
echo ""

echo "Running tests with coverage..."
echo "=============================="
go test ./repository -cover -coverprofile=coverage.out

echo ""
echo "Generating HTML coverage report..."
go tool cover -html=coverage.out -o screenshots/coverage_report.html

echo ""
echo "Coverage by function:"
echo "===================="
go tool cover -func=coverage.out

echo ""
echo "✅ All test reports generated!"
echo ""
echo "Screenshots to capture:"
echo "1. Terminal output above (this entire output)"
echo "2. Docker Desktop showing running containers"
echo "3. Coverage report at: screenshots/coverage_report.html"
echo ""
echo "Files generated:"
echo "- coverage.out (coverage data)"
echo "- screenshots/coverage_report.html (HTML report)"
