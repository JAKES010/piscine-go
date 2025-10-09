#!/bin/bash

# Check if HERO_ID is set
if [ -z "$HERO_ID" ]; then
  echo "HERO_ID is not set. Use: export HERO_ID=<id>"
  exit 1
fi

# Fetch JSON data
DATA=$(curl -s https://acad.learn2earn.ng/assets/superhero/all.json)

# Extract and print the 'relatives' of the hero with matching ID
echo "$DATA" | jq -r --arg id "$HERO_ID" '.[] | select(.id == ($id | tonumber)) | .connections.relatives'

