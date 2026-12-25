param(
  [Parameter(Mandatory=$true)][string]$Version,
  [ValidateSet('stable','beta','test','dev')][string]$Channel='beta',
  [switch]$Publish,
  [switch]$BuildInstaller,
  [switch]$ReuseComponents,
  [switch]$LauncherRevolution,
  [switch]$HolidayUpdate,
  [string]$WireVersion,
  [string]$SiteRoot,
  [string]$DevAccountId
)
$ErrorActionPreference='Stop'
$revisionArgs=@()
if($WireVersion){
  if($Channel -ne 'beta' -or $Version -notmatch '^1\.1\.(0|[1-9][0-9]*)\.[1-9][0-9]*$' -or $WireVersion -notmatch '^1\.1\.(0|[1-9][0-9]*)$'){throw 'A wire version requires a four-component public BETA revision.'}
  if($LauncherRevolution -or $HolidayUpdate -or $BuildInstaller){throw 'A compatibility BETA revision cannot replay the campaign or generate a standalone installer.'}
  $revisionArgs=@('-release-version',$Version)
}else{$WireVersion=$Version}
if($LauncherRevolution -and ($Channel -ne 'beta' -or $Version -ne '1.1.26')){throw 'LauncherRevolution is only for the official 1.1.26 BETA.'}
if($HolidayUpdate -and ($Channel -ne 'stable' -or $Version -ne '1.1.28')){throw 'HolidayUpdate is only for the official 1.1.28 STABLE.'}
$root=$PSScriptRoot
if (!$SiteRoot) { $SiteRoot=Join-Path (Split-Path $root -Parent) 'sintet-id' }
$SiteRoot=[IO.Path]::GetFullPath($SiteRoot)
Set-Location -LiteralPath $root
$go=Join-Path $root '_tools\go\bin\go.exe'
if (!(Test-Path -LiteralPath $go)) { $go=Get-Command go.exe -CommandType Application | Select-Object -First 1 -ExpandProperty Source }
$keyName=if($Channel -eq 'dev'){'update-dev-signing-key.pem'}else{'update-signing-key.pem'}
$key=Join-Path $env:USERPROFILE ('.sintet-release/'+$keyName)
$channelFlag=if($Channel -eq 'stable'){''}else{$Channel}
$channelArgs=@()
if($channelFlag){$channelArgs=@('-channel',$channelFlag)}
$buildVersion=& $go run .\cmd\update-release -build-for $WireVersion @channelArgs
if($LASTEXITCODE -ne 0){throw 'Invalid release version.'}
if($BuildInstaller -and $Channel -in @('test','dev')){throw 'The public installer requires a public release.'}
if(-not(Test-Path -LiteralPath $key)){
  throw 'The existing signing key is required.'
}
$public=& $go run .\cmd\update-release -key $key -public-key
if($LASTEXITCODE -ne 0 -or $public.Length -ne 64){throw 'Could not read the update signing key.'}
$release=Join-Path $root 'Release\updates'
if ($Publish) {
  if ($Channel -eq 'dev' -and $DevAccountId -notmatch '^[a-f0-9]{8}(?:-[a-f0-9]{4}){3}-[a-f0-9]{12}$') { throw 'Pass the approved tester UUID as -DevAccountId.' }
  if ((git remote get-url --push --all origin) -ne 'https://github.com/zzoyn522-sys/sintet-launcher.git') { throw 'Publish from the private launcher checkout.' }
  if (git status --porcelain) { throw 'Commit the source before publishing.' }
  $source=git rev-parse HEAD
  $sourceTree=git rev-parse 'HEAD^{tree}'
  $releaseRef="refs/heads/releases/$Channel/$Version"
  $existing=git ls-remote origin $releaseRef
  if ($LASTEXITCODE -ne 0) { throw 'Could not check the private release ref.' }
  if ($existing) {
    git fetch --no-tags origin $releaseRef
    if ($LASTEXITCODE -ne 0) { throw 'Could not read the private release ref.' }
    $releaseCommit=($existing -split '\s+')[0]
    if ((git rev-parse "$releaseCommit^") -ne $source) { throw 'This private release ref already belongs to a different source commit.' }
  } else {
    $releaseCommit=git commit-tree $sourceTree -p $source -m "Release Sintet $Version $($Channel.ToUpperInvariant())"
    if ($LASTEXITCODE -ne 0) { throw 'Could not prepare the private release commit.' }
  }
  $releaseRefs=@(('{0}:{1}' -f $releaseCommit,$releaseRef))
  if ($Channel -in @('beta','stable')) {
    if ((git branch --show-current) -ne 'main' -or (Get-Content VERSION -Raw).Trim() -ne $Version) { throw 'Public releases must be built from main with the matching VERSION.' }
    $releaseRefs+=('{0}:refs/heads/main' -f $source)
  }
  git push --atomic --dry-run --no-follow-tags origin @releaseRefs
  if ($LASTEXITCODE -ne 0) { throw 'Resolve the private repository changes before publication.' }
}
New-Item -ItemType Directory -Path $release -Force | Out-Null
if(-not $ReuseComponents){
  & (Join-Path $root 'bridge\build.ps1')
  cmd /c native\build.bat
  if($LASTEXITCODE -ne 0){throw 'Overlay build failed.'}
}
if($Channel -ne 'dev') { & (Join-Path $root 'updater\build.ps1') -Version $Version -UpdatePublicKey $public }
elseif (!(Test-Path -LiteralPath 'updater/Sintet-Update.exe')) { & (Join-Path $root 'updater\build.ps1') -Version $Version }
$launcher=Join-Path $release "Sintet-$buildVersion.exe"
$ldflags="-s -w -H windowsgui -X main.launcherVersion=$buildVersion -X main.launcherDisplayVersion=$WireVersion -X main.updatePublicKeyHex=$public -X main.defaultIdentityURL=https://sintet.xyz"
if($channelFlag){$ldflags+=" -X main.launcherChannel=$channelFlag"}
if($revisionArgs.Count){$ldflags+=" -X main.launcherPublicVersion=$Version"}
if($LauncherRevolution){$ldflags+=" -X main.launcherRevolutionBuild=$buildVersion"}
if($HolidayUpdate){$ldflags+=" -X main.holidayUpdateBuild=$buildVersion"}
if($Channel -eq 'dev') { $ldflags=$ldflags.Replace(" -X main.updatePublicKeyHex=$public",'') }
& $go build -trimpath -tags desktop,production -ldflags $ldflags -o $launcher .
if($LASTEXITCODE -ne 0){throw 'Launcher build failed.'}
$manifest=Join-Path $release "$Channel-$Version.json"
& $go run .\cmd\update-release -key $key -version $buildVersion -display-version $WireVersion -exe $launcher -manifest $manifest @channelArgs @revisionArgs
if($LASTEXITCODE -ne 0){throw 'Manifest signing failed.'}
& $go run .\cmd\update-release -key $key -verify $manifest
if($LASTEXITCODE -ne 0){throw 'Manifest signature check failed.'}
if($BuildInstaller){
  Copy-Item -LiteralPath $launcher -Destination (Join-Path $root 'installer\resources\Sintet-launcher.exe') -Force
  & (Join-Path $root 'installer\build.ps1') -SkipLauncherBuild -Version $Version -Channel $Channel -UpdatePublicKey $public
}
if($Publish){
  if ((git rev-parse HEAD) -ne $source -or (git status --porcelain)) { throw 'Source changed while building. Review it before publishing.' }
  $site=$SiteRoot
  $guard=Join-Path $release "$Channel-$Version.guard.json"
  $rollout=@("--$Channel",$manifest,'--guard',$guard)
  if($Channel -eq 'test'){$rollout+=@('--testers','true')}
  Push-Location $site
  try{
    if($Channel -eq 'dev') {
      node scripts/publish-launcher-dev.mjs $manifest $DevAccountId
      if($LASTEXITCODE -ne 0){throw 'Could not publish the DEV release.'}
    } else {
      node scripts/publish-launcher-rollout.mjs upload @rollout
      if($LASTEXITCODE -ne 0){throw 'Could not upload the release.'}
      node scripts/publish-launcher-rollout.mjs activate @rollout
      if($LASTEXITCODE -ne 0){throw 'Could not activate the release.'}
    }
  }finally{Pop-Location}
  git push --atomic --no-follow-tags origin @releaseRefs
  if ($LASTEXITCODE -ne 0) { throw "Release is live. To retry GitHub sync without republishing, run: git push --atomic origin $($releaseRefs -join ' ')" }
}
$artifacts=@($launcher,$manifest)
if($BuildInstaller){$artifacts+=Join-Path $root 'Release\Sintet-Setup.exe'}
Get-Item -LiteralPath $artifacts | Select-Object FullName,Length,LastWriteTime
