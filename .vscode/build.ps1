param(
    [int]$Port = 8080
)

$ErrorActionPreference = "Stop"

$Root = (Resolve-Path (Join-Path (Split-Path -Parent $MyInvocation.MyCommand.Path) "..")).Path
$Dist = Join-Path $Root "dist"
$Icon = Join-Path $Root "assets\favicon.ico"
$Syso = Join-Path $Root "rsrc.syso"
$Name = "Shardir[$Port]"

$Platforms = @(
    @{ GOOS = "windows"; GOARCH = "amd64" },
    @{ GOOS = "windows"; GOARCH = "386" },
    @{ GOOS = "windows"; GOARCH = "arm64" },
    @{ GOOS = "linux"; GOARCH = "amd64" },
    @{ GOOS = "linux"; GOARCH = "386" },
    @{ GOOS = "linux"; GOARCH = "arm64" },
    @{ GOOS = "linux"; GOARCH = "arm" },
    @{ GOOS = "darwin"; GOARCH = "amd64" },
    @{ GOOS = "darwin"; GOARCH = "arm64" }
)

function Ensure-Rsrc {
    if (-not (Get-Command rsrc -ErrorAction SilentlyContinue)) {
        Write-Host "Installing rsrc for Windows exe icon..."
        go install github.com/akavel/rsrc@latest
    }
}

Push-Location $Root
try {
    if (-not (Test-Path $Icon)) {
        throw "Icon not found: $Icon"
    }

    New-Item -ItemType Directory -Force -Path $Dist | Out-Null
    Write-Host "Building $Name for all platforms -> dist\"

    foreach ($p in $Platforms) {
        $goos = $p.GOOS
        $goarch = $p.GOARCH
        $outName = "$Name-$goos-$goarch"
        if ($goos -eq "windows") {
            $outName += ".exe"
        }
        $outPath = Join-Path $Dist $outName

        Remove-Item $Syso -ErrorAction SilentlyContinue

        if ($goos -eq "windows") {
            Ensure-Rsrc
            $rsrcArch = switch ($goarch) {
                "386" { "386" }
                "arm64" { "arm64" }
                default { "amd64" }
            }
            & rsrc -arch $rsrcArch -ico $Icon -o $Syso
        }

        $env:GOOS = $goos
        $env:GOARCH = $goarch
        $env:CGO_ENABLED = "0"

        Write-Host "  $goos/$goarch -> $outName"
        go build -trimpath -ldflags "-s -w" -o $outPath .

        Remove-Item $Syso -ErrorAction SilentlyContinue
    }

    Write-Host "Done. Output: $Dist"
}
finally {
    Remove-Item Env:GOOS -ErrorAction SilentlyContinue
    Remove-Item Env:GOARCH -ErrorAction SilentlyContinue
    Remove-Item Env:CGO_ENABLED -ErrorAction SilentlyContinue
    Remove-Item $Syso -ErrorAction SilentlyContinue
    Pop-Location
}
