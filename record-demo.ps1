# PowerShell script to record terminal session using Start-Transcript
# Usage: .\record-demo.ps1

$outputFile = "env-sync-demo.txt"

Write-Host "Starting transcript recording..." -ForegroundColor Green
Write-Host "Output file: $outputFile" -ForegroundColor Yellow
Write-Host "Run your commands, then type 'Stop-Recording' to finish" -ForegroundColor Cyan
Write-Host ""

# Start transcript
Start-Transcript -Path $outputFile -Append

Write-Host "=== Recording Started ===" -ForegroundColor Green
Write-Host ""

# Example commands (you can modify these)
Write-Host "Building env-sync..." -ForegroundColor Yellow
go build -o env-sync.exe .

Write-Host "`nChecking for drift..." -ForegroundColor Yellow
.\env-sync.exe check --source testdata/sample.env --target testdata/sample.env.example

Write-Host "`nPreviewing fixes..." -ForegroundColor Yellow
.\env-sync.exe fix --dry-run --source testdata/sample.env --target testdata/sample.env.example

Write-Host "`nShowing diff..." -ForegroundColor Yellow
.\env-sync.exe diff --source testdata/sample.env --target testdata/sample.env.example

Write-Host "`n=== Recording Complete ===" -ForegroundColor Green
Write-Host "Transcript saved to: $outputFile" -ForegroundColor Cyan

# Stop transcript
Stop-Transcript
