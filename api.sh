#!/bin/bash

# Base URL
BASE_URL="http://localhost:8080/projects"

# Colors
GREEN='\033[0;32m'
RED='\033[0;31m'
NC='\033[0m' # No Color

function usage() {
    echo "Usage: $0 {list|get|create|update|delete} [args]"
    echo ""
    echo "Commands:"
    echo "  list [title]       Search projects (optional title filter)"
    echo "  get <id>           Get project by ID"
    echo "  create <title>     Create a new project"
    echo "  update <id> <title> Update a project title"
    echo "  delete <id>        Delete a project"
    exit 1
}

function check_deps() {
    if ! command -v curl &> /dev/null; then
        echo -e "${RED}Error: curl is not installed${NC}"
        exit 1
    fi
}

check_deps

# Use jq if available, otherwise just cat
PRINTER="cat"
if command -v jq &> /dev/null; then
    PRINTER="jq ."
fi

COMMAND=$1
shift

case "$COMMAND" in
    list)
        QUERY=""
        if [ ! -z "$1" ]; then
            QUERY="?title=$1"
        fi
        echo -e "${GREEN}Fetching projects...${NC}"
        curl -s -X GET "${BASE_URL}${QUERY}" | $PRINTER
        ;;
    get)
        if [ -z "$1" ]; then echo "Missing ID"; usage; fi
        ID=$1
        echo -e "${GREEN}Fetching project $ID...${NC}"
        curl -s -X GET "${BASE_URL}/$ID" | $PRINTER
        ;;
    create)
        if [ -z "$1" ]; then echo "Missing Title"; usage; fi
        TITLE=$1
        echo -e "${GREEN}Creating project '$TITLE'...${NC}"
        curl -s -X POST "${BASE_URL}" \
            -H "Content-Type: application/json" \
            -d "{\"title\": \"$TITLE\"}" | $PRINTER
        ;;
    update)
        if [ -z "$1" ] || [ -z "$2" ]; then echo "Missing ID or Title"; usage; fi
        ID=$1
        TITLE=$2
        echo -e "${GREEN}Updating project $ID to '$TITLE'...${NC}"
        curl -s -X PUT "${BASE_URL}/$ID" \
            -H "Content-Type: application/json" \
            -d "{\"title\": \"$TITLE\"}" | $PRINTER
        ;;
    delete)
        if [ -z "$1" ]; then echo "Missing ID"; usage; fi
        ID=$1
        echo -e "${GREEN}Deleting project $ID...${NC}"
        curl -s -X DELETE "${BASE_URL}/$ID" | $PRINTER
        ;;
    *)
        usage
        ;;
esac
