# Deploy Backend to Remote Server

$ServerIP = '34.10.248.60'
$User = 'daust'
# Path to PEM key in WSL (accessed from Windows)
$WslKeyPath = '\\wsl.localhost\Ubuntu-22.04\home\gallo\k-daust.pem'
$KeyPath = '.\k-daust.pem'

# 1. Copy key locally
if (-not (Test-Path $KeyPath)) {
    Write-Host "Key not found locally. Attempting to copy from WSL..."
    try {
        Copy-Item -Path $WslKeyPath -Destination $KeyPath -Force -ErrorAction Stop
        Write-Host "Key copied successfully."
    }
    catch {
        Write-Warning "Could not copy key from WSL. Please ensure '$KeyPath' exists in the current directory."
        exit 1
    }
}
else {
    Write-Host "Using existing local key: $KeyPath"
}

# 2. Create remote directory
Write-Host "Creating remote directory..."
ssh -i $KeyPath -o "StrictHostKeyChecking=no" "$User@$ServerIP" "mkdir -p ~/backend"

# 3. Copy files
Write-Host "Copying files..."
scp -i $KeyPath -r -o "StrictHostKeyChecking=no" go.mod go.sum Dockerfile docker-compose.yml .env ai-coach-prototype-484318-d21b31cabe00.json cmd internal scripts "$User@${ServerIP}:~/backend/"

# 4. Deploy
Write-Host "Deploying..."
ssh -i $KeyPath -o "StrictHostKeyChecking=no" "$User@$ServerIP" "cd ~/backend && sudo docker compose down && sudo docker compose build --no-cache && sudo docker compose up -d"

Write-Host "Deployment complete! Checking logs..."
Start-Sleep -Seconds 5
ssh -i $KeyPath -o "StrictHostKeyChecking=no" "$User@$ServerIP" "cd ~/backend && sudo docker compose logs --tail=20"
