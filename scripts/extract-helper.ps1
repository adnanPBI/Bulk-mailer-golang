# Code Extraction Helper
# This script helps identify and extract code blocks from IMPLEMENT.md

Write-Host "==================================" -ForegroundColor Cyan
Write-Host "Bulk Email Platform - Code Extractor" -ForegroundColor Cyan
Write-Host "==================================" -ForegroundColor Cyan
Write-Host ""

$implementFile = "IMPLEMENT.md"

if (-not (Test-Path $implementFile)) {
    Write-Host "ERROR: IMPLEMENT.md not found!" -ForegroundColor Red
    exit 1
}

Write-Host "Reading IMPLEMENT.md..." -ForegroundColor Yellow
$content = Get-Content $implementFile -Raw

# Find all file markers
$filePattern = 'File \d+: (.+?) - (.+?)\r?\ngo'
$matches = [regex]::Matches($content, $filePattern)

Write-Host "Found $($matches.Count) code files in IMPLEMENT.md`n" -ForegroundColor Green

Write-Host "Available Files to Extract:" -ForegroundColor Cyan
Write-Host "===========================" -ForegroundColor Cyan

$fileList = @()
$index = 1

foreach ($match in $matches) {
    $filePath = $match.Groups[1].Value.Trim()
    $description = $match.Groups[2].Value.Trim()
    
    $fileList += @{
        Index = $index
        Path = $filePath
        Description = $description
        Position = $match.Index
    }
    
    Write-Host "$index. $filePath" -ForegroundColor White
    Write-Host "   $description" -ForegroundColor Gray
    Write-Host ""
    
    $index++
}

Write-Host "`nPriority Extraction Order:" -ForegroundColor Yellow
Write-Host "=========================" -ForegroundColor Yellow
Write-Host ""

Write-Host "PRIORITY 1 - Core Database & Providers:" -ForegroundColor Green
Write-Host "  7. internal/providers/sendgrid/sendgrid.go"
Write-Host "  8. internal/providers/mailgun/mailgun.go"
Write-Host "  9. internal/providers/ses/ses.go"
Write-Host " 14. internal/database/database.go (complete version)"
Write-Host ""

Write-Host "PRIORITY 2 - Sending Engine:" -ForegroundColor Green
Write-Host " 10. internal/sender/engine.go"
Write-Host " 11. internal/sender/campaign.go (complete version)"
Write-Host ""

Write-Host "PRIORITY 3 - Queue System:" -ForegroundColor Green
Write-Host " 12. internal/queue/queue.go (complete version)"
Write-Host " 13. internal/queue/worker.go"
Write-Host ""

Write-Host "PRIORITY 4 - API & Auth:" -ForegroundColor Green
Write-Host " 15+. internal/auth/..."
Write-Host " 16+. web/handlers/..."
Write-Host ""

Write-Host "`nTo extract a file:" -ForegroundColor Cyan
Write-Host "1. Open IMPLEMENT.md"
Write-Host "2. Search for the file name (e.g., 'File 7: internal/providers/sendgrid')"
Write-Host "3. Copy the code between 'go' and the next 'File' marker"
Write-Host "4. Create the file and paste the code"
Write-Host ""

Write-Host "Quick Reference - Line Numbers:" -ForegroundColor Cyan
Write-Host "  Config:      ~80-240"
Write-Host "  Models:      ~240-504"
Write-Host "  Migration:   ~504-728"
Write-Host "  Interface:   ~752-843"
Write-Host "  SMTP:        ~844-1072"
Write-Host "  SendGrid:    ~1073-1205"
Write-Host "  Mailgun:     ~1207-1325"
Write-Host "  SES:         ~1327-1468"
Write-Host "  Engine:      ~1470-1617"
Write-Host "  Campaign:    ~1618-1923"
Write-Host "  Queue:       ~1933-2155"
Write-Host "  Worker:      ~2156-2280"
Write-Host "  Database:    ~2283-3500+"
Write-Host ""

Write-Host "TIP: Use Ctrl+F in your text editor to quickly find file markers!" -ForegroundColor Yellow
Write-Host ""

# Save file list to JSON for reference
$fileList | ConvertTo-Json | Out-File "file_list.json" -Encoding UTF8
Write-Host "✓ Saved file list to file_list.json" -ForegroundColor Green
