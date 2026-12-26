# Install the modus command on Windows.
#
#   irm https://github.com/dotlabshq/modus/releases/latest/download/install.ps1 | iex
#
# Settings, as environment variables:
#   MODUS_VERSION      version to install, such as 0.1.0 (default: latest release)
#   MODUS_INSTALL_DIR  target directory (default: %LOCALAPPDATA%\Programs\modus)
#   MODUS_BASE_URL     directory that holds the release files, for a mirror
#
# The script writes one file, modus.exe, into the target directory. It needs no
# administrator rights and does not change PATH.

function Install-Modus {
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue'
    $repo = 'https://github.com/dotlabshq/modus'

    # Windows PowerShell 5.1 may not offer TLS 1.2 by itself.
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

    # A 32-bit shell on a 64-bit system names the real one in the second variable.
    $machine = $env:PROCESSOR_ARCHITECTURE
    if ($env:PROCESSOR_ARCHITEW6432) { $machine = $env:PROCESSOR_ARCHITEW6432 }
    switch ($machine) {
        'AMD64' { $arch = 'amd64' }
        'ARM64' { $arch = 'arm64' }
        default { throw "modus install: no release for Windows on '$machine'; build from source: $repo" }
    }

    if ($env:MODUS_BASE_URL) {
        $base = $env:MODUS_BASE_URL.TrimEnd('/')
    } elseif ($env:MODUS_VERSION) {
        $base = "$repo/releases/download/v" + ($env:MODUS_VERSION -replace '^v', '')
    } else {
        $base = "$repo/releases/latest/download"
    }
    $dir = $env:MODUS_INSTALL_DIR
    if (-not $dir) { $dir = Join-Path $env:LOCALAPPDATA 'Programs\modus' }
    $asset = "modus_windows_$arch.exe"

    New-Item -ItemType Directory -Force -Path $dir | Out-Null
    $tmp = Join-Path $dir ('.modus-install.' + [Guid]::NewGuid().ToString('N'))
    New-Item -ItemType Directory -Path $tmp | Out-Null
    try {
        Write-Host "Downloading $asset"
        # .NET does not know PowerShell's current directory: use a full path.
        $file = Join-Path (Resolve-Path -LiteralPath $tmp).ProviderPath $asset
        $sums = Join-Path $tmp 'SHA256SUMS'
        Invoke-WebRequest -UseBasicParsing -Uri "$base/SHA256SUMS" -OutFile $sums
        Invoke-WebRequest -UseBasicParsing -Uri "$base/$asset" -OutFile $file

        $want = $null
        foreach ($line in Get-Content $sums) {
            $parts = $line -split '\s+', 2
            if ($parts.Count -eq 2 -and $parts[1].TrimStart('*') -eq $asset) { $want = $parts[0] }
        }
        if (-not $want) { throw "modus install: $asset is not listed in SHA256SUMS; nothing was installed" }
        # Not Get-FileHash: Windows PowerShell does not find it when it was
        # started from PowerShell 7, whose module path it inherits.
        $sha = [Security.Cryptography.SHA256]::Create()
        $stream = [IO.File]::OpenRead($file)
        try {
            $got = [BitConverter]::ToString($sha.ComputeHash($stream)) -replace '-', ''
        } finally {
            $stream.Dispose()
            $sha.Dispose()
        }
        if ($got -ne $want) { throw "modus install: checksum of $asset does not match; nothing was installed" }

        $about = & $file version
        if ($LASTEXITCODE -ne 0) { throw 'modus install: the downloaded file does not run on this system; nothing was installed' }
        $target = Join-Path $dir 'modus.exe'
        Move-Item -Force -Path $file -Destination $target
        Write-Host "Installed ${about}: $target"
    } finally {
        Remove-Item -Recurse -Force -Path $tmp -ErrorAction SilentlyContinue
    }

    if (($env:PATH -split ';') -notcontains $dir) {
        Write-Host "$dir is not on your PATH. Add it for your user, then open a new terminal:"
        Write-Host "  [Environment]::SetEnvironmentVariable('Path', [Environment]::GetEnvironmentVariable('Path', 'User') + ';$dir', 'User')"
    }
}

Install-Modus
