#!/bin/bash
# Run the frontend with the API endpoint pointing to the local Go server
export PUBLIC_API_ENDPOINT="http://localhost:8080/api"
echo "Starting Frontend with API endpoint: $PUBLIC_API_ENDPOINT"
yarn dev:astro
