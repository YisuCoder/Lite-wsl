param([Parameter(Mandatory=$true)][string]$Target)
$ErrorActionPreference='Stop'
$full=[IO.Path]::GetFullPath($Target)
$running=@(Get-Process -ErrorAction SilentlyContinue | Where-Object { try { $_.Path -and [string]::Equals([IO.Path]::GetFullPath($_.Path),$full,[StringComparison]::OrdinalIgnoreCase) } catch { $false } })
if($running.Count -gt 0){Write-Error ('目标正在运行，禁止覆盖：'+$full+'；PID='+($running.Id -join ','));exit 1}
if([IO.File]::Exists($full)){
 try{$stream=[IO.File]::Open($full,[IO.FileMode]::Open,[IO.FileAccess]::ReadWrite,[IO.FileShare]::None);$stream.Dispose()}
 catch{Write-Error ('目标无法取得独占访问，禁止覆盖：'+$full+'；'+$_.Exception.Message);exit 1}
}
Write-Output ('目标未运行且未检测到文件锁：'+$full)
