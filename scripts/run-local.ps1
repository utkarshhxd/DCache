param(
    [string]$GoExe = "go"
)

$ErrorActionPreference = "Stop"

Write-Host "Starting 3 local nodes..."

Start-Process -NoNewWindow $GoExe -ArgumentList "run","./cmd/dcache","--id","node-1","--grpc",":50051","--rest",":8080"
Start-Process -NoNewWindow $GoExe -ArgumentList "run","./cmd/dcache","--id","node-2","--grpc",":50052","--rest",":8081"
Start-Process -NoNewWindow $GoExe -ArgumentList "run","./cmd/dcache","--id","node-3","--grpc",":50053","--rest",":8082"

Write-Host "Nodes started."


