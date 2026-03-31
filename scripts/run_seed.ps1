#!/usr/bin/env pwsh
# run_seed.ps1 - Copy and run the teacher seed script on the remote server

$ServerIP = '34.10.248.60'
$User = 'daust'
$KeyPath = '.\k-daust.pem'

if (-not (Test-Path $KeyPath)) {
    $WslKeyPath = '\\wsl.localhost\Ubuntu-22.04\home\gallo\k-daust.pem'
    Write-Host "Key not found locally. Copying from WSL..."
    Copy-Item -Path $WslKeyPath -Destination $KeyPath -Force
}

Write-Host "Copying seed script to remote server..."
scp -i $KeyPath -o "StrictHostKeyChecking=no" `
    scripts/seed_teachers.go `
    "${User}@${ServerIP}:~/backend/scripts/seed_teachers.go"

Write-Host "Running seed script inside backend Docker container..."
ssh -i $KeyPath -o "StrictHostKeyChecking=no" "${User}@${ServerIP}" @"
cd ~/backend

# Run the seed script inside the backend container (has DB access and all Go deps)
sudo docker compose exec -T backend sh -c '
  cd /app &&
  cat > /tmp/seed_teachers.go << '"'"'GOEOF'"'"'
$(cat scripts/seed_teachers.go)
GOEOF
  go run /tmp/seed_teachers.go
'
"@

Write-Host "Downloading credentials CSV from server..."
scp -i $KeyPath -o "StrictHostKeyChecking=no" `
    "${User}@${ServerIP}:~/backend/teachers_credentials.csv" `
    ".\teachers_credentials.csv"

Write-Host "Done! Check teachers_credentials.csv"
