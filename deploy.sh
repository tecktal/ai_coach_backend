#!/bin/bash

# Deploy Backend to Remote Server

SERVER_IP="34.10.248.60"
USER="daust"
KEY_PATH="$HOME/k-daust.pem"

echo "Creating remote directory..."
ssh -i "$KEY_PATH" -o StrictHostKeyChecking=no "$USER@$SERVER_IP" "mkdir -p ~/backend"

echo "Copying files..."
cd /mnt/c/Users/HP/OneDrive/Documents/2-\ Surviving\ Tecktal/ai_coach/backend

scp -i "$KEY_PATH" -r -o StrictHostKeyChecking=no \
    go.mod \
    go.sum \
    Dockerfile \
    docker-compose.yml \
    .env \
    ai-coach-prototype-484318-d21b31cabe00.json \
    cmd \
    internal \
    "$USER@$SERVER_IP:~/backend/"

echo "Configuring remote environment..."
# Fix DATABASE_URL to use the correct container hostname and credentials
ssh -i "$KEY_PATH" -o StrictHostKeyChecking=no "$USER@$SERVER_IP" "sed -i 's|localhost:5432|directus-postgres-1:5432|g' ~/backend/.env"
ssh -i "$KEY_PATH" -o StrictHostKeyChecking=no "$USER@$SERVER_IP" "sed -i 's|postgres:postgres|directus_user:SuperSecureDBPassword|g' ~/backend/.env"

echo "Deploying..."
ssh -i "$KEY_PATH" -o StrictHostKeyChecking=no "$USER@$SERVER_IP" "cd ~/backend && sudo docker compose up -d --build"

echo "Deployment complete! Checking logs..."
sleep 5
ssh -i "$KEY_PATH" -o StrictHostKeyChecking=no "$USER@$SERVER_IP" "cd ~/backend && sudo docker compose logs --tail=20"
