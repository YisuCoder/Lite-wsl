param([Parameter(Mandatory=$true)][string]$Executable,[Parameter(Mandatory=$true)][string]$Output,[string]$DataDir='')
$ErrorActionPreference='Stop'
Add-Type -AssemblyName System.Drawing
Add-Type @'
using System;using System.Runtime.InteropServices;
public static class LiteWSLCapture {
 public struct RECT{public int Left,Top,Right,Bottom;}
 [StructLayout(LayoutKind.Sequential)] public struct POINT{public int X,Y;}
 [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h,out RECT r);
 [DllImport("user32.dll")] public static extern bool GetClientRect(IntPtr h,out RECT r);
 [DllImport("user32.dll")] public static extern bool ClientToScreen(IntPtr h,ref POINT p);
 [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
 [DllImport("user32.dll")] public static extern bool ShowWindow(IntPtr h,int c);
 public static string ClientBounds(IntPtr h){
  RECT r; POINT p; p.X=0;p.Y=0;
  if(!GetClientRect(h,out r)||!ClientToScreen(h,ref p)) return "";
  if(r.Right<=r.Left||r.Bottom<=r.Top) return "";
  return p.X+","+p.Y+","+(p.X+r.Right)+","+(p.Y+r.Bottom);
 }
}
'@
$runDir=$DataDir
$ownedDir=$false
if(-not $runDir){
 $runDir=Join-Path ([IO.Path]::GetTempPath()) ('lite-wsl-probe-'+[Guid]::NewGuid().ToString('N'))
 $ownedDir=$true
}
[IO.Directory]::CreateDirectory($runDir)|Out-Null
$proc=$null
try{
 $proc=Start-Process -FilePath $Executable -ArgumentList @('--demo','--data-dir',('"'+$runDir+'"')) -PassThru
 $owned=$proc.StartTime
 $deadline=[DateTime]::UtcNow.AddSeconds(25)
 do{Start-Sleep -Milliseconds 200;$proc.Refresh();if($proc.HasExited){throw 'window not available'};$h=$proc.MainWindowHandle}while($h -eq 0 -and [DateTime]::UtcNow -lt $deadline)
 if($h -eq 0){throw 'window not available'}
 [LiteWSLCapture]::ShowWindow($h,5)|Out-Null
 # 不置顶、不抢前台、不移动鼠标：截图不应打断用户正在进行的开发工作。
 if([LiteWSLCapture]::GetForegroundWindow() -ne $h){Write-Warning 'window is not foreground; the capture may include overlapping windows'}
 $r=New-Object LiteWSLCapture+RECT;[LiteWSLCapture]::GetWindowRect($h,[ref]$r)|Out-Null
 # 等待窗口完成首次布局：部分启动路径会先创建很小的窗口，过早截图会得到空白图。
 $deadline=[DateTime]::UtcNow.AddSeconds(12)
 do{
  Start-Sleep -Milliseconds 300
  $bounds=[LiteWSLCapture]::ClientBounds($h)
  if($bounds){
   $p=$bounds.Split(',');$r=New-Object LiteWSLCapture+RECT
   $r.Left=[int]$p[0];$r.Top=[int]$p[1];$r.Right=[int]$p[2];$r.Bottom=[int]$p[3]
  }
  $w=$r.Right-$r.Left;$ht=$r.Bottom-$r.Top
 }while(($w -lt 800 -or $ht -lt 600) -and [DateTime]::UtcNow -lt $deadline)
 if($w -lt 800 -or $ht -lt 600){throw "window did not finish layout: ${w}x${ht}"}
 Start-Sleep -Milliseconds 900
 $bmp=New-Object Drawing.Bitmap $w,$ht
 $g=[Drawing.Graphics]::FromImage($bmp)
 $g.CopyFromScreen($r.Left,$r.Top,0,0,$bmp.Size)
 [IO.Directory]::CreateDirectory([IO.Path]::GetDirectoryName($Output))|Out-Null
 $bmp.Save($Output,[Drawing.Imaging.ImageFormat]::Png)
 $g.Dispose();$bmp.Dispose()
 [pscustomobject]@{OwnedPID=$proc.Id;Handle=$h;Rect="$($r.Left),$($r.Top),$w,$ht";Output=$Output;CapturedAt=[DateTime]::UtcNow.ToString('o')}|ConvertTo-Json
}finally{
 if($null -ne $proc){$proc.Refresh();if(-not $proc.HasExited -and $proc.StartTime -eq $owned){Stop-Process -Id $proc.Id -Force;[void]$proc.WaitForExit(5000)};$proc.Dispose()}
 if($ownedDir){for($i=0;$i -lt 8 -and [IO.Directory]::Exists($runDir);$i++){try{[IO.Directory]::Delete($runDir,$true)}catch{if($i -eq 7){throw};Start-Sleep -Milliseconds 250}}}
}
