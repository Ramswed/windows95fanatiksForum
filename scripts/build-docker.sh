#!/bin/bash

# Script de build pour simplifier la construction des images Docker
# Usage: ./scripts/build-docker.sh [options]

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Default values
IMAGE_NAME="forum"
IMAGE_TAG="latest"
BUILD_ARGS=""
NO_CACHE=false
PUSH=false

# Parse arguments
while [[ $# -gt 0 ]]; do
    case $1 in
        -t|--tag)
            IMAGE_TAG="$2"
            shift 2
            ;;
        -n|--name)
            IMAGE_NAME="$2"
            shift 2
            ;;
        --no-cache)
            NO_CACHE=true
            shift
            ;;
        --push)
            PUSH=true
            shift
            ;;
        -h|--help)
            echo "Usage: $0 [OPTIONS]"
            echo ""
            echo "Options:"
            echo "  -t, --tag TAG       Tag for the image (default: latest)"
            echo "  -n, --name NAME     Name for the image (default: forum)"
            echo "  --no-cache          Build without using cache"
            echo "  --push              Push image to registry after build"
            echo "  -h, --help          Show this help message"
            echo ""
            echo "Examples:"
            echo "  $0                          # Build with default settings"
            echo "  $0 -t v1.0.0                # Build with specific tag"
            echo "  $0 --no-cache               # Build without cache"
            echo "  $0 -t v1.0.0 --push         # Build and push to registry"
            exit 0
            ;;
        *)
            echo -e "${RED}Unknown option: $1${NC}"
            echo "Use -h or --help for usage information"
            exit 1
            ;;
    esac
done

# Check if Docker is installed
if ! command -v docker &> /dev/null; then
    echo -e "${RED}Error: Docker is not installed${NC}"
    exit 1
fi

# Check if Dockerfile exists
if [ ! -f "Dockerfile" ]; then
    echo -e "${RED}Error: Dockerfile not found in current directory${NC}"
    exit 1
fi

# Build command
BUILD_CMD="docker build"

if [ "$NO_CACHE" = true ]; then
    BUILD_CMD="$BUILD_CMD --no-cache"
fi

BUILD_CMD="$BUILD_CMD -t ${IMAGE_NAME}:${IMAGE_TAG} ."

echo -e "${GREEN}Building Docker image: ${IMAGE_NAME}:${IMAGE_TAG}${NC}"
echo -e "${YELLOW}Command: $BUILD_CMD${NC}"
echo ""

# Execute build
if eval "$BUILD_CMD"; then
    echo -e "${GREEN}✓ Image built successfully: ${IMAGE_NAME}:${IMAGE_TAG}${NC}"
    
    # Show image info
    echo ""
    echo -e "${YELLOW}Image information:${NC}"
    docker images "${IMAGE_NAME}:${IMAGE_TAG}" --format "table {{.Repository}}\t{{.Tag}}\t{{.Size}}\t{{.CreatedAt}}"
    
    # Push if requested
    if [ "$PUSH" = true ]; then
        echo ""
        echo -e "${YELLOW}Pushing image to registry...${NC}"
        if docker push "${IMAGE_NAME}:${IMAGE_TAG}"; then
            echo -e "${GREEN}✓ Image pushed successfully${NC}"
        else
            echo -e "${RED}✗ Failed to push image${NC}"
            exit 1
        fi
    fi
    
    echo ""
    echo -e "${GREEN}Build completed successfully!${NC}"
    echo ""
    echo "To run the container:"
    echo "  docker run -p 8080:8080 ${IMAGE_NAME}:${IMAGE_TAG}"
    echo ""
    echo "Or use docker-compose:"
    echo "  docker-compose up"
else
    echo -e "${RED}✗ Build failed${NC}"
    exit 1
fi

