[CmdletBinding()]
param([Parameter(Mandatory=$true)][string]$ExpectedVersion)
$ErrorActionPreference='Stop'
$repository='https://github.com/TechSavageWorks/Server-Inventory-Configuration-Manager'
# A test build (X.Y.Z-test.N) is a prerelease: it is read from its own tag, and
# the stable feed (latest release) must not name it.
$isTest=$ExpectedVersion -match '^\d+\.\d+\.\d+-test\.[1-9]\d*$'
$base=if($isTest){"$repository/releases/download/v$ExpectedVersion"}else{"$repository/releases/latest/download"}
$temp=Join-Path $env:TEMP ('SICM-ReleaseVerify-'+[guid]::NewGuid().ToString('N'))
New-Item $temp -ItemType Directory -Force|Out-Null
try{
    $manifestPath=Join-Path $temp 'update-manifest.json'
    Invoke-WebRequest -UseBasicParsing -Uri "$base/update-manifest.json" -OutFile $manifestPath
    $manifest=Get-Content $manifestPath -Raw|ConvertFrom-Json
    if($manifest.app_id -ne 'Server-Inventory-Configuration-Manager'){throw 'Public manifest app identity mismatch.'}
    if($manifest.version -ne $ExpectedVersion){throw "Public manifest version $($manifest.version) does not match $ExpectedVersion."}
    if($manifest.asset.name -ne 'Server-Inventory-Configuration-Manager.exe'){throw 'Public manifest asset name mismatch.'}
    $exe=Join-Path $temp $manifest.asset.name
    Invoke-WebRequest -UseBasicParsing -Uri $manifest.asset.url -OutFile $exe
    if((Get-Item $exe).Length -ne [int64]$manifest.asset.size){throw 'Public asset size mismatch.'}
    $hash=(Get-FileHash $exe -Algorithm SHA256).Hash.ToLowerInvariant()
    if($hash -ne ([string]$manifest.asset.sha256).ToLowerInvariant()){throw 'Public asset SHA-256 mismatch.'}
    & (Join-Path $PSScriptRoot 'Test-Binary.ps1') -ExecutablePath $exe -ExpectedVersion $ExpectedVersion
    $svg=Join-Path $temp 'Server-Inventory-Configuration-Manager.svg'
    Invoke-WebRequest -UseBasicParsing -Uri "$base/Server-Inventory-Configuration-Manager.svg" -OutFile $svg
    $expectedSvg=(Get-FileHash (Join-Path $PSScriptRoot '..\src\app\assets\icons\server-inventory.svg') -Algorithm SHA256).Hash
    if((Get-FileHash $svg -Algorithm SHA256).Hash -ne $expectedSvg){throw 'Public editable SVG differs from release source.'}
    $master=Join-Path $temp 'Server-Inventory-Configuration-Manager-Illustrator.svg'
    Invoke-WebRequest -UseBasicParsing -Uri "$base/Server-Inventory-Configuration-Manager-Illustrator.svg" -OutFile $master
    $expectedMaster=(Get-FileHash (Join-Path $PSScriptRoot '..\src\app\assets\icons\source\server-inventory-illustrator.svg') -Algorithm SHA256).Hash
    if((Get-FileHash $master -Algorithm SHA256).Hash -ne $expectedMaster){throw 'Public Illustrator master differs from the original approved source.'}
    $preview=Join-Path $temp 'Report-Preview.png'
    Invoke-WebRequest -UseBasicParsing -Uri "$base/Report-Preview.png" -OutFile $preview
    $expectedPreview=(Get-FileHash (Join-Path $PSScriptRoot '..\build\report-validation\report-summary.png') -Algorithm SHA256).Hash
    if((Get-FileHash $preview -Algorithm SHA256).Hash -ne $expectedPreview){throw 'Public report preview differs from the validated synthetic report.'}
    $appPreview=Join-Path $temp 'Application-Preview.png'
    Invoke-WebRequest -UseBasicParsing -Uri "$base/Application-Preview.png" -OutFile $appPreview
    $expectedAppPreview=(Get-FileHash (Join-Path $PSScriptRoot '..\build\workspace-validation\setup-desktop.png') -Algorithm SHA256).Hash
    if((Get-FileHash $appPreview -Algorithm SHA256).Hash -ne $expectedAppPreview){throw 'Public application preview differs from the validated fixture.'}
    $agent=Join-Path $temp 'simm-agent-linux-amd64'
    Invoke-WebRequest -UseBasicParsing -Uri "$base/simm-agent-linux-amd64" -OutFile $agent
    $expectedAgent=(Get-FileHash (Join-Path $PSScriptRoot '..\dist\simm-agent-linux-amd64') -Algorithm SHA256).Hash
    if((Get-FileHash $agent -Algorithm SHA256).Hash -ne $expectedAgent){throw 'Public Linux agent differs from the built agent.'}
    if($isTest){
        $stablePath=Join-Path $temp 'stable-manifest.json'
        Invoke-WebRequest -UseBasicParsing -Uri "$repository/releases/latest/download/update-manifest.json" -OutFile $stablePath
        $stable=Get-Content $stablePath -Raw|ConvertFrom-Json
        if([string]$stable.version -match '-test\.'){throw "The stable feed names test build $($stable.version)."}
        Write-Host "Stable feed still names $($stable.version)."
    }
    Write-Host 'Public updater feed and release asset verification passed.'
}
finally{Remove-Item $temp -Recurse -Force -ErrorAction SilentlyContinue}
