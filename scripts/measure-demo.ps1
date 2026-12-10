param(
 [Parameter(Mandatory=$true)][string]$Executable,
 [Parameter(Mandatory=$true)][string]$Output,
 [int]$SecondsPerPhase=4,
 [string]$ExpectedSha256='',
 [switch]$StageToTemp
)
$ErrorActionPreference='Stop'
# 记录被测二进制哈希，避免把旧候选的数据当成新候选；可选 -ExpectedSha256 强制校验。
$sourceHash=(Get-FileHash -LiteralPath $Executable -Algorithm SHA256).Hash.ToLowerInvariant()
if($ExpectedSha256 -ne '' -and $sourceHash -ne $ExpectedSha256.ToLowerInvariant()){throw ('候选哈希不匹配：实际 '+$sourceHash+'，期望 '+$ExpectedSha256)}
# 只采样本脚本启动的 demo；唯一数据目录避免读取或改动用户设置。
Add-Type @'
using System;
using System.Runtime.InteropServices;
public static class LiteWSLProbeWindow {
 [DllImport("user32.dll")] public static extern bool ShowWindow(IntPtr hwnd,int command);
 [DllImport("user32.dll")] public static extern bool PostMessage(IntPtr hwnd,uint msg,IntPtr wParam,IntPtr lParam);
}
'@
$runDir=Join-Path ([IO.Path]::GetTempPath()) ('lite-wsl-probe-'+[Guid]::NewGuid().ToString('N'))
[IO.Directory]::CreateDirectory($runDir)|Out-Null
$proc=$null
$launchPath=$Executable
if($StageToTemp){$launchPath=Join-Path $runDir 'lite-wsl-probe.exe';Copy-Item -LiteralPath $Executable -Destination $launchPath}
$clock=[Diagnostics.Stopwatch]::StartNew()
$rows=[Collections.Generic.List[object]]::new()
try {
 $proc=Start-Process -FilePath $launchPath -ArgumentList @('--demo','--data-dir',('"'+$runDir+'"')) -PassThru
 $ownedStart=$proc.StartTime
 $deadline=[DateTime]::UtcNow.AddSeconds(20)
 do {Start-Sleep -Milliseconds 100;$proc.Refresh();if($proc.HasExited){throw '测试进程在创建窗口前退出'};$handle=$proc.MainWindowHandle} while($handle -eq 0 -and [DateTime]::UtcNow -lt $deadline)
 if($handle -eq 0){throw '20 秒内没有获得主窗口句柄'}
 $startupMs=$clock.Elapsed.TotalMilliseconds
 $lastCpu=$proc.TotalProcessorTime.TotalMilliseconds
 $lastMs=$clock.Elapsed.TotalMilliseconds
 foreach($phase in @('initial','steady','hidden','refresh','toggle')) {
  if($phase -eq 'hidden'){[LiteWSLProbeWindow]::ShowWindow($handle,0)|Out-Null}else{[LiteWSLProbeWindow]::ShowWindow($handle,5)|Out-Null}
  $until=$clock.Elapsed.TotalSeconds+$SecondsPerPhase
  $i=0
  while($clock.Elapsed.TotalSeconds -lt $until){
   if($phase -eq 'refresh' -and $i%4 -eq 0){[LiteWSLProbeWindow]::PostMessage($handle,0x100,[IntPtr]0x74,[IntPtr]0)|Out-Null;[LiteWSLProbeWindow]::PostMessage($handle,0x101,[IntPtr]0x74,[IntPtr]0)|Out-Null}
   if($phase -eq 'toggle'){$command=5;if($i%2 -eq 0){$command=0};[LiteWSLProbeWindow]::ShowWindow($handle,$command)|Out-Null}
   Start-Sleep -Milliseconds 250
   $proc.Refresh();if($proc.HasExited){throw '测试进程在采样期间退出'}
   $ms=$clock.Elapsed.TotalMilliseconds;$cpu=$proc.TotalProcessorTime.TotalMilliseconds
   $rows.Add([pscustomobject]@{Phase=$phase;ElapsedMs=$ms;CPUPercentSingleCore=100*($cpu-$lastCpu)/($ms-$lastMs);WorkingSetBytes=$proc.WorkingSet64;PrivateBytes=$proc.PrivateMemorySize64;Threads=$proc.Threads.Count;Handles=$proc.HandleCount})
   $lastCpu=$cpu;$lastMs=$ms;$i++
  }
 }
 $summary=@($rows|Group-Object Phase|ForEach-Object{[pscustomobject]@{Phase=$_.Name;Samples=$_.Count;CPUPercentMean=($_.Group|Measure-Object CPUPercentSingleCore -Average).Average;WorkingSetMiBLast=$_.Group[-1].WorkingSetBytes/1MB;PrivateMiBLast=$_.Group[-1].PrivateBytes/1MB;ThreadsLast=$_.Group[-1].Threads;HandlesLast=$_.Group[-1].Handles}})
 $report=[pscustomobject]@{CapturedAt=[DateTime]::UtcNow.ToString('o');Executable=$launchPath;SourceExecutable=$Executable;SourceSha256=$sourceHash;StagedToTemp=[bool]$StageToTemp;OwnedPID=$proc.Id;StartupMs=$startupMs;StartupEndpoint='Start-Process 调用前至 MainWindowHandle 非零；不是首个可交互帧';Mode='仅 demo；toggle 是同一窗口隐藏/显示，不是新建多个实例';Summary=$summary;Samples=$rows}
 $json=$report|ConvertTo-Json -Depth 6
 [IO.Directory]::CreateDirectory([IO.Path]::GetDirectoryName($Output))|Out-Null
 [IO.File]::WriteAllText($Output,$json,[Text.UTF8Encoding]::new($false))
 $report|Select-Object CapturedAt,OwnedPID,StartupMs,StartupEndpoint,Summary|ConvertTo-Json -Depth 4
} finally {
 # 仅结束本脚本捕获且开始时间一致的 demo，绝不按程序名结束用户实例。
 if($null -ne $proc){$proc.Refresh();if(-not $proc.HasExited -and $proc.StartTime -eq $ownedStart){Stop-Process -Id $proc.Id -Force;[void]$proc.WaitForExit(5000)}}
 if($null -ne $proc){$proc.Dispose()}
 for($retry=0;$retry -lt 8 -and [IO.Directory]::Exists($runDir);$retry++){
  try{[IO.Directory]::Delete($runDir,$true)}catch{if($retry -eq 7){throw};Start-Sleep -Milliseconds 250}
 }
}
