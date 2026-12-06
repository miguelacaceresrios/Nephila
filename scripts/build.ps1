# Compila Nephila en Windows: frontend Svelte y luego dist/nephila.exe (sin consola).
$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot

Push-Location (Join-Path $root "frontend")
try {
    npm install
    if ($LASTEXITCODE -ne 0) { throw "npm install falló" }
    npm run build
    if ($LASTEXITCODE -ne 0) { throw "npm run build falló" }
} finally { Pop-Location }

Push-Location $root
try {
    go build -trimpath -ldflags "-s -w -H=windowsgui" -o dist/nephila.exe .
    if ($LASTEXITCODE -ne 0) { throw "go build falló" }
    Write-Output "Listo: dist/nephila.exe"
} finally { Pop-Location }
