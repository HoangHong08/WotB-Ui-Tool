#!/bin/bash
# Docker Build and Test Script for WoT Blitz Mod Studio
# Simplifies the Docker build and test process

set -e

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DOCKER_IMAGE="wotb-mod-studio:test"
CONTAINER_NAME="wotb-test-run"
RESULTS_DIR="$PROJECT_ROOT/.docker-test-results"

echo -e "${BLUE}╔════════════════════════════════════════════════════════════════╗${NC}"
echo -e "${BLUE}║   WoT Blitz Mod Studio - Docker Build & Test Script           ║${NC}"
echo -e "${BLUE}╚════════════════════════════════════════════════════════════════╝${NC}"
echo ""

# ============================================================================
# STEP 1: Create results directory
# ============================================================================
echo -e "${YELLOW}[1/4]${NC} Setting up results directory..."
mkdir -p "$RESULTS_DIR"
echo "  ✅ Results dir: $RESULTS_DIR"
echo ""

# ============================================================================
# STEP 2: Build Docker image
# ============================================================================
echo -e "${YELLOW}[2/4]${NC} Building Docker image..."
echo "  → Building: $DOCKER_IMAGE"
echo "  → Dockerfile: Dockerfile.test"
echo "  → Target: test stage (includes testing tools)"
echo ""

if docker build \
    -f "$PROJECT_ROOT/Dockerfile.test" \
    -t "$DOCKER_IMAGE" \
    --target test \
    "$PROJECT_ROOT"; then
    echo -e "  ${GREEN}✅ Docker image built successfully${NC}"
else
    echo -e "  ${RED}✗ Docker build failed${NC}"
    exit 1
fi

echo ""

# ============================================================================
# STEP 3: Run tests inside container
# ============================================================================
echo -e "${YELLOW}[3/4]${NC} Running tests inside container..."
echo ""

# Remove old container if exists
docker rm -f "$CONTAINER_NAME" 2>/dev/null || true

# Run test container
if docker run \
    --name "$CONTAINER_NAME" \
    --rm \
    -v "$RESULTS_DIR:/test/results" \
    "$DOCKER_IMAGE"; then
    echo -e "${GREEN}✅ Tests completed successfully${NC}"
    TEST_EXIT=0
else
    echo -e "${RED}✗ Tests failed${NC}"
    TEST_EXIT=1
fi

echo ""

# ============================================================================
# STEP 4: Display results
# ============================================================================
echo -e "${YELLOW}[4/4]${NC} Displaying test results..."
echo ""

if [ -f "$RESULTS_DIR/DOCKER_TEST_REPORT.md" ]; then
    echo -e "${GREEN}✅ Test report generated:${NC}"
    echo ""
    head -100 "$RESULTS_DIR/DOCKER_TEST_REPORT.md"
    echo ""
    echo "  📄 Full report: $RESULTS_DIR/DOCKER_TEST_REPORT.md"
fi

if [ -f "$RESULTS_DIR/SYSTEM_DEPENDENCIES.txt" ]; then
    echo ""
    echo -e "${GREEN}✅ System dependencies list:${NC}"
    head -30 "$RESULTS_DIR/SYSTEM_DEPENDENCIES.txt"
fi

echo ""
echo -e "${BLUE}╔════════════════════════════════════════════════════════════════╗${NC}"
echo -e "${BLUE}║                    SUMMARY                                     ║${NC}"
echo -e "${BLUE}╚════════════════════════════════════════════════════════════════╝${NC}"
echo ""
echo "📊 Results saved to: $RESULTS_DIR"
echo ""
echo "Files generated:"
ls -lh "$RESULTS_DIR" | tail -n +2 | awk '{print "  - " $9 " (" $5 ")"}'
echo ""

# ============================================================================
# Build and tag runtime image
# ============================================================================
echo -e "${YELLOW}Building optimized runtime image...${NC}"

if docker build \
    -f "$PROJECT_ROOT/Dockerfile.test" \
    -t "wotb-studio:latest" \
    --target runtime \
    "$PROJECT_ROOT"; then
    echo -e "${GREEN}✅ Runtime image ready${NC}"
    echo "  Tag: wotb-studio:latest"
    echo ""
    docker images wotb-studio wotb-mod-studio --format "table {{.Repository}}\t{{.Tag}}\t{{.Size}}"
fi

echo ""

if [ $TEST_EXIT -eq 0 ]; then
    echo -e "${GREEN}✅ All tests passed - Application is production-ready${NC}"
else
    echo -e "${RED}✗ Some tests failed - Please review results${NC}"
fi

echo ""

exit $TEST_EXIT
