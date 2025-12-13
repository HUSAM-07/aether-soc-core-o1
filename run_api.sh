#!/bin/bash

export PATH=$PATH:/usr/local/go/bin

# Check if go is installed
if ! command -v go &> /dev/null; then
    echo "Error: 'go' command not found."
    echo "Please install Go from https://go.dev/dl/ or ensure it is in your PATH."
    exit 1
fi

# Source the root .env file if it exists
if [ -f .env ]; then
    echo "Sourcing .env file..."
    export $(grep -v '^#' .env | xargs)
fi

# Map frontend keys to backend keys if they exist
if [ -n "$REACT_APP_SHODAN_API_KEY" ]; then
    export SHODAN_API_KEY="$REACT_APP_SHODAN_API_KEY"
fi
if [ -n "$REACT_APP_WHO_API_KEY" ]; then
    export WHO_API_KEY="$REACT_APP_WHO_API_KEY"
fi

cd aether-api-main
# Ensure dependencies are up to date
echo "Updating dependencies..."
go get -u github.com/chromedp/chromedp
go get -u github.com/chromedp/cdproto
go mod tidy
# Run the server
# Default port is 8080, Host is 0.0.0.0
export PORT=8080
export HOST=0.0.0.0
export ALLOWED_ORIGINS="*"
echo "Starting Aether API on http://$HOST:$PORT"
go run main.go
