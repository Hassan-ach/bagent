# Install bagent on Windows from the published releases.
#
#   irm https://raw.githubusercontent.com/Hassan-ach/bagent/main/install.ps1 | iex
#
# With options:
#   & ([scriptblock]::Create((irm https://raw.githubusercontent.com/Hassan-ach/bagent/main/install.ps1))) -Version 0.1.0
#
# Works with Windows PowerShell 5.1 and PowerShell 7. Keep this file ASCII:
# 5.1 does not read UTF-8 from a download.
param(
    [string]$Version,
    [string]$Dir,
    [string]$DataDir,
    [switch]$NoCatalog,
    [switch]$Skill,
    [switch]$NoSkill,
    [switch]$Yes,
    [switch]$NoPath,
    [switch]$Uninstall,
    [switch]$Help
)

function Install-Bagent {
    param($Version, $Dir, $DataDir, $NoCatalog, $Skill, $NoSkill, $Yes, $NoPath, $Uninstall, $Help)

    # Local to this function: the caller's session keeps its own settings.
    # Failures are thrown, because exit would close the user's window.
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue'

    $repo = 'https://github.com/Hassan-ach/bagent'
    # Overridden by the tests to serve a fake release.
    $releases = if ($env:BAGENT_RELEASES_URL) { $env:BAGENT_RELEASES_URL } else { "$repo/releases" }
    $sources = if ($env:BAGENT_SOURCES_URL) { $env:BAGENT_SOURCES_URL } else { "$repo/archive/refs/tags" }

    function Say($text) { Write-Host $text }
    function Step($text) {
        Write-Host '==> ' -ForegroundColor Magenta -NoNewline
        Write-Host $text
    }
    function Fail($text) { throw "bagent install: $text" }

    function Fetch($url, $file) {
        $client = New-Object System.Net.WebClient
        try { $client.DownloadFile($url, $file) } finally { $client.Dispose() }
    }

    # Get-Release downloads a file and refuses it unless its checksum matches.
    function Get-Release($name) {
        if (-not $sums.ContainsKey($name)) { Fail "release $Version has no $name" }
        $file = Join-Path $tmp $name
        try { Fetch "$base/$name" $file } catch { Fail "could not download $base/$name" }
        $hash = (Get-FileHash -LiteralPath $file -Algorithm SHA256).Hash
        if ($hash -ne $sums[$name]) { Fail "checksum mismatch for $name, nothing was installed" }
        return $file
    }

    function Expand-Tar($file, $target) {
        New-Item -ItemType Directory -Force -Path $target | Out-Null
        # Windows' own tar: the one from Git reads C: as a host name.
        $tar = "$env:SystemRoot\System32\tar.exe"
        if (-not (Test-Path -LiteralPath $tar)) { $tar = 'tar' }
        & $tar -xzf $file -C $target
        if ($LASTEXITCODE -ne 0) { Fail "could not unpack $file" }
    }

    # Get-Catalog returns the folder of the release's catalog.
    function Get-Catalog {
        $archive = "bagent_${Version}_catalog.tar.gz"
        $target = Join-Path $tmp 'catalog'
        if ($sums.ContainsKey($archive)) {
            Expand-Tar (Get-Release $archive) $target
        } else {
            # Releases before the catalog archive: use the tagged sources.
            Say "    this release has no catalog archive; using the sources of v$Version (no checksum)"
            $file = Join-Path $tmp 'source.tar.gz'
            try { Fetch "$sources/v$Version.tar.gz" $file } catch { Fail 'could not download the catalog' }
            Expand-Tar $file $target
        }
        $found = @($target) + @(Get-ChildItem -LiteralPath $target -Directory | ForEach-Object { $_.FullName }) |
            ForEach-Object { Join-Path $_ 'catalog' } |
            Where-Object { Test-Path -LiteralPath (Join-Path $_ 'baseline.yaml') } |
            Select-Object -First 1
        if (-not $found) { Fail 'the downloaded catalog is not usable' }
        return $found
    }

    # Put-Binary replaces a program. Windows locks a running one but lets it be
    # renamed, so an open bagent does not block an update.
    function Put-Binary($source, $name) {
        $target = Join-Path $Dir $name
        $old = "$target.old"
        Copy-Item -LiteralPath $source -Destination "$target.new" -Force
        Remove-Item -LiteralPath $old -Force -ErrorAction SilentlyContinue
        if (Test-Path -LiteralPath $target) { Move-Item -LiteralPath $target -Destination $old -Force }
        Move-Item -LiteralPath "$target.new" -Destination $target -Force
        Remove-Item -LiteralPath $old -Force -ErrorAction SilentlyContinue
    }

    function Copy-Tree($from, $to) {
        Get-ChildItem -LiteralPath $from -Force | Copy-Item -Destination $to -Recurse -Force
    }

    # Install-Catalog merges the release's catalog into the installed one. Files
    # from the previous release are dropped first; anything else is the user's.
    function Install-Catalog($from) {
        $catalog = Join-Path $DataDir 'catalog'
        $stage = "$catalog.new"
        $list = "$catalog.files"
        if (Test-Path -LiteralPath $stage) { Remove-Item -LiteralPath $stage -Recurse -Force }
        New-Item -ItemType Directory -Force -Path $stage | Out-Null
        if (Test-Path -LiteralPath $catalog) {
            Copy-Tree $catalog $stage
            if (Test-Path -LiteralPath $list) {
                foreach ($name in [IO.File]::ReadAllLines($list)) {
                    Remove-Item -LiteralPath (Join-Path $stage $name) -Force -ErrorAction SilentlyContinue
                }
            }
        }
        $root = (Get-Item -LiteralPath $from).FullName
        $files = @(Get-ChildItem -LiteralPath $root -Recurse -File -Force | ForEach-Object { $_.FullName.Substring($root.Length + 1) })
        Copy-Tree $root $stage
        # Deepest first, so that a folder left empty empties its parent.
        Get-ChildItem -LiteralPath $stage -Recurse -Directory -Force | Sort-Object { $_.FullName.Length } -Descending |
            Where-Object { -not (Get-ChildItem -LiteralPath $_.FullName -Force | Select-Object -First 1) } |
            ForEach-Object { Remove-Item -LiteralPath $_.FullName -Force }
        if (Test-Path -LiteralPath $catalog) {
            $previous = "$catalog.previous"
            if (Test-Path -LiteralPath $previous) { Remove-Item -LiteralPath $previous -Recurse -Force }
            Move-Item -LiteralPath $catalog -Destination $previous
        }
        Move-Item -LiteralPath $stage -Destination $catalog
        [IO.File]::WriteAllLines($list, [string[]]$files)
    }

    # Set-Catalog points bagent at the catalog unless the user chose another.
    function Set-Catalog {
        $catalog = Join-Path $DataDir 'catalog'
        $bagent = Join-Path $Dir 'bagent.exe'
        $config = @(& $bagent config show)
        if ($config -match '^catalog: \(not set') {
            $saved = & $bagent config set-catalog $catalog | Select-Object -First 1
            if ($LASTEXITCODE -ne 0) { Fail "could not configure the catalog; run: bagent config set-catalog `"$catalog`"" }
            Say "    $saved"
        } elseif ($config -notcontains "catalog.path: $catalog") {
            $current = $config -match '^catalog\.(path|repo|url): ' -replace '^catalog\.\w+: ', '' | Select-Object -First 1
            Say "    your configured catalog is unchanged: $current"
            Say "    to use the new one: bagent config set-catalog `"$catalog`""
        }
    }

    # Confirm-Choice returns whether the user agrees. Enter means yes; $default is
    # used when PowerShell runs with -NonInteractive and refuses to ask.
    function Confirm-Choice($question, $default) {
        if ($env:BAGENT_ANSWERS) { # set by the tests, one letter per question
            $answer = $env:BAGENT_ANSWERS.Substring(0, 1)
            $env:BAGENT_ANSWERS = $env:BAGENT_ANSWERS.Substring(1)
        } else {
            try { $answer = Read-Host "$question [Y/n]" } catch { return $default }
        }
        return (-not $answer) -or ($answer -match '^\s*(y|$)')
    }

    # Install-Skill copies the bagent-cli skill. A copy the user edited is kept: it
    # no longer has the checksum saved when it was installed.
    function Install-Skill($from) {
        $source = Get-ChildItem -Path (Join-Path $from '*/skills/bagent-cli/SKILL.md') | Select-Object -First 1
        if (-not $source) {
            Say "    release $Version has no bagent skill; skipped"
            return
        }
        $record = Join-Path $DataDir 'skill.sha256'
        if (Test-Path -LiteralPath $skillFile) {
            $current = (Get-FileHash -LiteralPath $skillFile -Algorithm SHA256).Hash
            $known = if (Test-Path -LiteralPath $record) { [IO.File]::ReadAllText($record).Trim() }
            if ($current -ne $known -and $current -ne (Get-FileHash -LiteralPath $source.FullName -Algorithm SHA256).Hash) {
                Say "    you changed $skillFile, so it was kept"
                Say '    to replace it: bagent skill install --force'
                return
            }
        }
        # --dir keeps a project in the current folder out of it.
        & (Join-Path $Dir 'bagent.exe') skill install --force --catalog $from --dir $tmp | Out-Null
        if ($LASTEXITCODE -ne 0) { Fail 'could not install the skill' }
        New-Item -ItemType Directory -Force -Path $DataDir | Out-Null
        [IO.File]::WriteAllText($record, (Get-FileHash -LiteralPath $skillFile -Algorithm SHA256).Hash)
        if (Test-Path -LiteralPath (Join-Path $userHome '.claude')) {
            Say '    Claude Code reads another folder: bagent skill install --dest ~/.claude/skills'
        }
    }

    # Edit-UserPath adds or removes $Dir in the user's PATH and reports a change.
    # It works on the registry because the usual API would expand %VARIABLES%.
    function Edit-UserPath([bool]$add) {
        $key = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment', $true)
        try {
            $raw = [string]$key.GetValue('Path', '', [Microsoft.Win32.RegistryValueOptions]::DoNotExpandEnvironmentNames)
            $entries = @($raw -split ';' | Where-Object { $_ })
            $others = @($entries | Where-Object { [Environment]::ExpandEnvironmentVariables($_).TrimEnd('\') -ne $Dir })
            $listed = $others.Count -ne $entries.Count
            if ($add -eq $listed) { return $false }
            if ($add) { $others = $entries + $Dir }
            $key.SetValue('Path', ($others -join ';'), [Microsoft.Win32.RegistryValueKind]::ExpandString)
        } finally { $key.Dispose() }
        # Setting any variable through the API tells open programs to reload.
        [Environment]::SetEnvironmentVariable('BAGENT_PATH_CHANGED', '1', 'User')
        [Environment]::SetEnvironmentVariable('BAGENT_PATH_CHANGED', $null, 'User')
        return $true
    }

    if ($Help) {
        Say @'
Install bagent (and its alias bgt), with the resource catalog and the skill that
teaches coding agents to use bagent. In a terminal, it asks about those two.

Options:
  -Version <x.y.z>  release to install (default: latest)
  -Dir <path>       where the programs go (default: %LOCALAPPDATA%\Programs\bagent)
  -DataDir <path>   where the catalog goes (default: %LOCALAPPDATA%\bagent)
  -NoCatalog        do not install the catalog
  -Skill            install the bagent-cli skill to ~/.agents/skills
  -NoSkill          do not install the skill
  -Yes              install both without asking
  -NoPath           do not add the programs to your PATH
  -Uninstall        remove the programs; the catalog, skill and settings are kept
  -Help             show this help

Without a terminal, the catalog is installed and the skill is not, unless you say so.
Run it again to update. Resources and profiles you added to the catalog are kept.
'@
        return
    }

    if (-not $env:LOCALAPPDATA -and -not ($Dir -and $DataDir)) { Fail 'LOCALAPPDATA is not set; use -Dir and -DataDir' }
    if (-not $Dir) { $Dir = Join-Path $env:LOCALAPPDATA 'Programs\bagent' }
    if (-not $DataDir) {
        # bagent looks in the same place.
        $xdg = $env:XDG_DATA_HOME
        $share = if ($xdg -and [IO.Path]::IsPathRooted($xdg)) { $xdg } else { $env:LOCALAPPDATA }
        $DataDir = Join-Path $share 'bagent'
    }
    $shell = $ExecutionContext.SessionState.Path
    $Dir = $shell.GetUnresolvedProviderPathFromPSPath($Dir).TrimEnd('\')
    $DataDir = $shell.GetUnresolvedProviderPathFromPSPath($DataDir).TrimEnd('\')
    # The home folder as bagent itself sees it.
    $userHome = if ($env:USERPROFILE) { $env:USERPROFILE } else { $env:HOME }
    $skillFile = Join-Path $userHome '.agents/skills/bagent-cli/SKILL.md'

    if ($Uninstall) {
        foreach ($name in 'bagent.exe', 'bgt.exe', 'bagent.exe.old', 'bgt.exe.old') {
            $file = Join-Path $Dir $name
            if (Test-Path -LiteralPath $file) { Remove-Item -LiteralPath $file -Force }
        }
        if (-not $NoPath) { Edit-UserPath $false | Out-Null }
        Say "Removed bagent and bgt from $Dir."
        if (Test-Path -LiteralPath $DataDir) { Say "The catalog is still in $DataDir. It may hold resources and profiles you added." }
        if (Test-Path -LiteralPath $skillFile) { Say "The bagent skill is still in $(Split-Path $skillFile)." }
        return
    }

    if (-not [Environment]::Is64BitOperatingSystem) { Fail "no build for 32-bit Windows; build from source: $repo" }
    # Older systems do not offer TLS 1.2 by default, and GitHub requires it.
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

    # What to install besides the programs: options first, then what is already
    # here (so a second run updates it), then the user.
    $canAsk = $env:BAGENT_ANSWERS -or (-not $env:CI -and [Environment]::UserInteractive -and -not [Console]::IsInputRedirected)
    $catalogDir = Join-Path $DataDir 'catalog'
    $withCatalog = if ($NoCatalog) { $false }
    elseif ($Yes -or -not $canAsk -or (Test-Path -LiteralPath $catalogDir)) { $true }
    else { Confirm-Choice "Install the resource catalog to ${catalogDir}?" $true }
    $withSkill = if ($NoSkill) { $false }
    elseif ($Skill -or $Yes -or (Test-Path -LiteralPath $skillFile)) { $true }
    elseif (-not $canAsk) { $false }
    else { Confirm-Choice "Install the bagent skill for your coding agents to $(Split-Path $skillFile)?" $false }

    $tmp = Join-Path ([IO.Path]::GetTempPath()) ('bagent-' + [Guid]::NewGuid().ToString('N'))
    New-Item -ItemType Directory -Path $tmp | Out-Null
    try {
        $Version = "$Version" -replace '^v', ''
        $base = if ($Version) { "$releases/download/v$Version" } else { "$releases/latest/download" }
        $sumFile = Join-Path $tmp 'checksums.txt'
        try { Fetch "$base/checksums.txt" $sumFile } catch {
            $wanted = if ($Version) { $Version } else { 'the latest release' }
            Fail "could not find $wanted at $base"
        }
        $sums = @{}
        foreach ($line in [IO.File]::ReadAllLines($sumFile)) {
            if ($line -match '^([0-9a-fA-F]{64}) [ *](.+)$') { $sums[$Matches[2]] = $Matches[1] }
        }
        if (-not $Version) {
            $Version = $sums.Keys | ForEach-Object { if ($_ -match '^bagent_(.+)_windows_amd64\.zip$') { $Matches[1] } } | Select-Object -First 1
            if (-not $Version) { Fail 'the latest release has no build for Windows' }
            # Stay on this release even if a newer one appears meanwhile.
            $base = "$releases/download/v$Version"
        }

        # Windows on Arm runs this build too.
        Step "Downloading bagent $Version for Windows"
        $name = "bagent_${Version}_windows_amd64"
        Expand-Archive -LiteralPath (Get-Release "$name.zip") -DestinationPath $tmp -Force
        if ($withCatalog -or $withSkill) {
            Step 'Downloading the catalog'
            $catalogSource = Get-Catalog
        }

        # Everything is downloaded and checked: only now touch the machine.
        Step "Installing to $Dir"
        New-Item -ItemType Directory -Force -Path $Dir | Out-Null
        foreach ($program in 'bagent.exe', 'bgt.exe') { Put-Binary (Join-Path (Join-Path $tmp $name) $program) $program }
        if ($withCatalog) {
            New-Item -ItemType Directory -Force -Path $DataDir | Out-Null
            Step "Installing the catalog to $(Join-Path $DataDir 'catalog')"
            Install-Catalog $catalogSource
            Set-Catalog
        }
        if ($withSkill) {
            Step "Installing the bagent skill to $(Split-Path $skillFile)"
            Install-Skill $catalogSource
        }

        Say ''
        Say "bagent $Version is installed."
        if ($NoPath) {
            Say "Add it to your PATH: $Dir"
        } elseif (Edit-UserPath $true) {
            Say 'It was added to your PATH. Terminals that are already open need a restart.'
        }
        if (-not $NoPath -and ($env:Path -split ';') -notcontains $Dir) { $env:Path = "$env:Path;$Dir" }
        if (@(& (Join-Path $Dir 'bagent.exe') config show) -match '^catalog: \(not set') {
            Say 'No catalog is set. Run this again to install it, or use yours: bagent config set-catalog <path>'
        }
        Say 'Then, in a project:  cd my-project; bagent'
    } finally {
        Remove-Item -LiteralPath $tmp -Recurse -Force -ErrorAction SilentlyContinue
    }
}

# Called last, so a download cut short runs nothing.
Install-Bagent $Version $Dir $DataDir $NoCatalog $Skill $NoSkill $Yes $NoPath $Uninstall $Help
