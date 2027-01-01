# Windows installer, against a fake release served from disk (no network).
#   ./tests/e2e/windows/test_install.ps1 bin/bagent.exe
param([Parameter(Mandatory)][string]$Bagent)
$ErrorActionPreference = 'Stop'

$onWindows = $env:OS -eq 'Windows_NT'
$script = Join-Path $PSScriptRoot '../../../install.ps1'
$root = Join-Path ([IO.Path]::GetTempPath()) ('bagent test ' + [Guid]::NewGuid().ToString('N'))
$bin = Join-Path $root 'bin dir'
$data = Join-Path $root 'data dir'
$catalog = Join-Path $data 'catalog'
$configFile = Join-Path $root 'config.yaml'
$script:failed = 0

function Check($name, $ok) {
    if ($ok) { Write-Host "PASS: $name" } else { Write-Host "FAIL: $name`n$out"; $script:failed++ }
}

function Write-File($path, $text) {
    New-Item -ItemType Directory -Force -Path (Split-Path $path) | Out-Null
    [IO.File]::WriteAllText($path, $text)
}

function New-Release($version, $resource) {
    $rel = Join-Path $root "rel/download/v$version"
    $stage = Join-Path $root "stage/$version"
    $name = "bagent_${version}_windows_amd64"
    New-Item -ItemType Directory -Force -Path $rel, "$stage/$name" | Out-Null
    foreach ($program in 'bagent.exe', 'bgt.exe') { Copy-Item $Bagent "$stage/$name/$program" }
    Compress-Archive -Path "$stage/$name" -DestinationPath "$rel/$name.zip"
    Write-File "$stage/catalog/baseline.yaml" 'resources: []'
    Write-File "$stage/catalog/$resource/file" $version
    Write-File "$stage/catalog/profiles/shipped.yaml" 'id: shipped'
    $skillDir = "$stage/catalog/engineering/skills/bagent-cli"
    Write-File "$skillDir/SKILL.md" "# bagent-cli $version"
    Copy-Item (Join-Path $PSScriptRoot '../../../catalog/engineering/skills/bagent-cli/manifest.yaml') $skillDir
    $tar = if ($onWindows) { "$env:SystemRoot\System32\tar.exe" } else { 'tar' }
    & $tar -czf "$rel/bagent_${version}_catalog.tar.gz" -C $stage catalog
    $sums = Get-ChildItem $rel -Filter 'bagent_*' | ForEach-Object { (Get-FileHash $_.FullName).Hash.ToLower() + '  ' + $_.Name }
    [IO.File]::WriteAllLines("$rel/checksums.txt", [string[]]$sums)
    $latest = Join-Path $root 'rel/latest'
    if (Test-Path $latest) { Remove-Item $latest -Recurse -Force }
    New-Item -ItemType Directory -Force -Path $latest | Out-Null
    Copy-Item $rel "$latest/download" -Recurse
}

# Install runs the script the way `irm | iex` does and returns its messages.
function Install([hashtable]$options) {
    $all = @{ Dir = $bin; DataDir = $data; NoPath = $true }
    foreach ($name in $options.Keys) { $all[$name] = $options[$name] }
    $code = [scriptblock]::Create([IO.File]::ReadAllText($script))
    try { return (& $code @all 6>&1 | Out-String) } catch { return "ERROR $_" }
}

New-Item -ItemType Directory -Path $root | Out-Null
$env:BAGENT_CONFIG = $configFile
$env:CI = 'true' # no questions, except where a test answers them
$homes = $env:USERPROFILE, $env:HOME
$env:USERPROFILE = $env:HOME = Join-Path $root 'home'
$skill = Join-Path $root 'home/.agents/skills/bagent-cli/SKILL.md'
function Get-Skill { if (Test-Path $skill) { [IO.File]::ReadAllText($skill) } }
$env:BAGENT_RELEASES_URL = 'file:///' + $root.Replace('\', '/').TrimStart('/').Replace(' ', '%20') + '/rel'
try {
    New-Release '1.0.0' 'old'
    $out = Install @{}
    Check 'install reports the version' ($out -match 'bagent 1\.0\.0 is installed')
    Check 'install puts both programs' ((Test-Path "$bin/bagent.exe") -and (Test-Path "$bin/bgt.exe"))
    Check 'install configures the catalog' (@(& $Bagent config show) -contains "catalog.path: $catalog")

    Check 'install names the config file' ($out -match 'Saved catalog config')
    Check 'no skill without a terminal or -Skill' (-not (Test-Path $skill))
    $out = Install @{ Skill = $true }
    Check '-Skill installs the skill' ((Get-Skill) -eq '# bagent-cli 1.0.0')

    Write-File "$catalog/profiles/mine.yaml" 'id: mine'
    New-Release '1.1.0' 'new'
    # A running bagent must not block the update.
    $open = if ($onWindows) { [IO.File]::Open("$bin/bagent.exe", 'Open', 'Read', 'Read, Delete') }
    $out = Install @{}
    if ($open) { $open.Dispose() }
    Check 'update reports the version' ($out -match 'bagent 1\.1\.0 is installed')
    Check 'update keeps user profiles' (Test-Path "$catalog/profiles/mine.yaml")
    Check 'update adds new files' ((Get-Content "$catalog/new/file" -ErrorAction SilentlyContinue) -eq '1.1.0')
    Check 'update drops removed files' (-not (Test-Path "$catalog/old"))
    Check 'update keeps the previous catalog' (Test-Path "$catalog.previous/old/file")

    Check 'update refreshes the skill' ((Get-Skill) -eq '# bagent-cli 1.1.0')

    Write-File $skill 'mine'
    $out = Install @{ Skill = $true }
    Check 'own skill is kept' ((Get-Skill) -eq 'mine' -and $out -match 'skill install --force')

    # Questions: no to the catalog, yes to the skill.
    Remove-Item $skill
    $env:BAGENT_ANSWERS = 'ny'
    $env:BAGENT_CONFIG = Join-Path $root 'other.yaml'
    $data2 = Join-Path $root 'data two'
    $out = Install @{ DataDir = $data2 }
    Check 'a declined catalog is not installed' (-not (Test-Path "$data2/catalog") -and -not (Test-Path $env:BAGENT_CONFIG))
    Check 'a declined catalog explains the next step' ($out -match 'No catalog is set')
    Check 'the skill installs without the catalog' ((Get-Skill) -eq '# bagent-cli 1.1.0')
    $env:BAGENT_CONFIG = $configFile

    $own = Join-Path $root 'stage/1.0.0/catalog'
    & $Bagent config set-catalog $own | Out-Null
    $out = Install @{}
    Check 'own catalog is reported' ($out -match 'catalog is unchanged')
    Check 'own catalog stays configured' (@(& $Bagent config show) -contains "catalog.path: $own")

    $pinned = Join-Path $root 'pinned'
    $out = Install @{ Version = 'v1.0.0'; Dir = $pinned; NoCatalog = $true }
    Check 'pinned version' ($out -match 'bagent 1\.0\.0 is installed')
    Check '-NoCatalog leaves the catalog' ((Get-Content "$catalog/new/file" -ErrorAction SilentlyContinue) -eq '1.1.0')

    $out = Install @{ Version = '9.9.9'; Dir = (Join-Path $root 'none') }
    Check 'unknown version fails clearly' ($out -match 'ERROR.*could not find 9\.9\.9')

    [IO.File]::AppendAllText((Join-Path $root 'rel/download/v1.1.0/bagent_1.1.0_windows_amd64.zip'), 'tampered')
    $none = Join-Path $root 'none'
    $out = Install @{ Dir = $none }
    Check 'tampered download is refused' ($out -match 'ERROR.*checksum mismatch')
    Check 'tampered download installs nothing' (-not (Test-Path $none))

    if ($onWindows) {
        $key = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment', $true)
        $read = { [string]$key.GetValue('Path', '', 'DoNotExpandEnvironmentNames') }
        $before = & $read
        try {
            $key.SetValue('Path', '%USERPROFILE%\keep;C:\other', 'ExpandString')
            Install @{ Version = '1.0.0'; NoPath = $false } | Out-Null
            Install @{ Version = '1.0.0'; NoPath = $false } | Out-Null
            Check 'PATH gets one entry and keeps variables' ((& $read) -eq "%USERPROFILE%\keep;C:\other;$bin")
            Install @{ Uninstall = $true; NoPath = $false } | Out-Null
            Check 'uninstall restores PATH' ((& $read) -eq '%USERPROFILE%\keep;C:\other')
        } finally {
            $key.SetValue('Path', $before, 'ExpandString')
            $key.Dispose()
        }
    } else {
        Install @{ Uninstall = $true } | Out-Null
    }
    Check 'uninstall removes the programs' (-not (Test-Path "$bin/bagent.exe") -and -not (Test-Path "$bin/bgt.exe"))
    Check 'uninstall keeps the catalog' (Test-Path "$catalog/profiles/mine.yaml")
} finally {
    $env:USERPROFILE, $env:HOME = $homes
    Remove-Item $root -Recurse -Force -ErrorAction SilentlyContinue
}
if ($script:failed) { throw "$($script:failed) check(s) failed" }
Write-Host 'Windows installer: all checks passed'
