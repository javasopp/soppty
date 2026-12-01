param(
    [string]$PayloadDir = "",
    [string]$Version = "0.3.3",
    [string]$SetupPath = "",
    [string]$Dir = "",
    [string]$LaunchFile = "",
    [switch]$Silent,
    [switch]$Uninstall
)

$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Windows.Forms
Add-Type -AssemblyName System.Drawing

function Show-Failure([string]$Message) {
    [System.Windows.Forms.MessageBox]::Show($Message, "Soppty 安装程序", 'OK', 'Error') | Out-Null
}

function Get-DefaultInstallDir {
    if (Test-Path -LiteralPath 'D:\') { return 'D:\soppty' }
    $local = [Environment]::GetFolderPath('LocalApplicationData')
    if ([string]::IsNullOrWhiteSpace($local)) { $local = $env:USERPROFILE }
    return (Join-Path $local 'Programs\Soppty')
}

function Normalize-InstallDir([string]$Value) {
    $Value = $Value.Trim().Trim('"')
    if ([string]::IsNullOrWhiteSpace($Value)) { throw '请选择安装目录。' }
    if (-not [IO.Path]::IsPathRooted($Value)) { throw '安装目录必须是绝对路径。' }
    $Full = [IO.Path]::GetFullPath($Value).TrimEnd('\')
    if ($Full -match '^[A-Za-z]:$') { throw '不能直接安装到磁盘根目录，请选择子目录。' }
    return $Full
}

function New-SopptyShortcut([string]$LinkPath, [string]$Exe, [string]$Target) {
    $Parent = Split-Path -Parent $LinkPath
    if (-not (Test-Path -LiteralPath $Parent)) { New-Item -ItemType Directory -Path $Parent -Force | Out-Null }
    $Shell = New-Object -ComObject WScript.Shell
    $Shortcut = $Shell.CreateShortcut($LinkPath)
    $Shortcut.TargetPath = $Exe
    $Shortcut.WorkingDirectory = $Target
    $Shortcut.IconLocation = "$Exe,0"
    $Shortcut.Description = 'Soppty'
    $Shortcut.Save()
}

function Install-Soppty([string]$Target, [string]$StartMenuFolder, [bool]$DesktopShortcut) {
    $Target = Normalize-InstallDir $Target
    if ([string]::IsNullOrWhiteSpace($PayloadDir) -or -not (Test-Path -LiteralPath $PayloadDir)) { throw '安装包内容不完整。' }
    if ([string]::IsNullOrWhiteSpace($StartMenuFolder)) { $StartMenuFolder = 'Soppty' }
    if ($StartMenuFolder -match '[\\/:*?"<>|]') { throw '开始菜单文件夹名称不能包含路径分隔符。' }
    New-Item -ItemType Directory -Path $Target -Force | Out-Null
    $Exe = Join-Path $Target 'soppty.exe'
    # An upgrade while the old copy is running would otherwise fail on the
    # locked executable. Close only the copy in this install directory.
    Get-Process -Name soppty -ErrorAction SilentlyContinue |
        Where-Object { $_.Path -eq $Exe } |
        Stop-Process -Force -ErrorAction SilentlyContinue
    Copy-Item -Path (Join-Path $PayloadDir '*') -Destination $Target -Recurse -Force
    if (-not (Test-Path -LiteralPath $Exe)) { throw '安装包缺少 soppty.exe。' }
    $Uninstaller = Join-Path $Target 'uninstall.exe'
    if (-not [string]::IsNullOrWhiteSpace($SetupPath) -and (Test-Path -LiteralPath $SetupPath)) {
        $Source = (Resolve-Path -LiteralPath $SetupPath).Path
        if (-not [string]::Equals($Source, $Uninstaller, [StringComparison]::OrdinalIgnoreCase)) {
            Copy-Item -LiteralPath $Source -Destination $Uninstaller -Force
        }
    }
    $Programs = [Environment]::GetFolderPath('Programs')
    $MenuFolder = Join-Path $Programs $StartMenuFolder
    New-SopptyShortcut (Join-Path $MenuFolder 'Soppty.lnk') $Exe $Target
    $DesktopLink = Join-Path ([Environment]::GetFolderPath('Desktop')) 'Soppty.lnk'
    if ($DesktopShortcut) { New-SopptyShortcut $DesktopLink $Exe $Target } elseif (Test-Path -LiteralPath $DesktopLink) { Remove-Item -LiteralPath $DesktopLink -Force -ErrorAction SilentlyContinue }
    $Key = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\Soppty'
    New-Item -Path $Key -Force | Out-Null
    Set-ItemProperty -Path $Key -Name DisplayName -Value 'Soppty' -Force
    Set-ItemProperty -Path $Key -Name DisplayVersion -Value $Version -Force
    Set-ItemProperty -Path $Key -Name Publisher -Value 'Soppty contributors' -Force
    Set-ItemProperty -Path $Key -Name InstallLocation -Value $Target -Force
    Set-ItemProperty -Path $Key -Name DisplayIcon -Value $Exe -Force
    Set-ItemProperty -Path $Key -Name StartMenuFolder -Value $StartMenuFolder -Force
    Set-ItemProperty -Path $Key -Name UninstallString -Value ('"' + $Uninstaller + '"') -Force
    Set-ItemProperty -Path $Key -Name QuietUninstallString -Value ('"' + $Uninstaller + '" --silent') -Force
    Set-ItemProperty -Path $Key -Name NoModify -Value 1 -Type DWord -Force
    Set-ItemProperty -Path $Key -Name NoRepair -Value 1 -Type DWord -Force
    return $Exe
}

function Uninstall-Soppty([string]$Target, [bool]$Quiet) {
    if ([string]::IsNullOrWhiteSpace($Target)) {
        if ([string]::IsNullOrWhiteSpace($SetupPath)) { throw '找不到卸载目录。' }
        $Target = Split-Path -Parent $SetupPath
    }
    $Target = Normalize-InstallDir $Target
    if (-not $Quiet) {
        $Answer = [System.Windows.Forms.MessageBox]::Show("确定要从下面目录卸载 Soppty？" + [Environment]::NewLine + [Environment]::NewLine + $Target, '卸载 Soppty', 'YesNo', 'Question')
        if ($Answer -ne 'Yes') { return }
    }
    $Exe = Join-Path $Target 'soppty.exe'
    try {
        $Running = Get-Process -Name soppty -ErrorAction SilentlyContinue
        if ($Running) { $Running | Where-Object { $_.Path -eq $Exe } | Stop-Process -Force -ErrorAction SilentlyContinue }
    } catch {}
    $Programs = [Environment]::GetFolderPath('Programs')
    Get-ChildItem -LiteralPath $Programs -Recurse -Filter 'Soppty.lnk' -ErrorAction SilentlyContinue | Remove-Item -Force -ErrorAction SilentlyContinue
    Remove-Item -LiteralPath (Join-Path ([Environment]::GetFolderPath('Desktop')) 'Soppty.lnk') -Force -ErrorAction SilentlyContinue
    Remove-Item -Path 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\Soppty' -Recurse -Force -ErrorAction SilentlyContinue
    if (-not $Quiet) { [System.Windows.Forms.MessageBox]::Show("Soppty 已卸载。" + [Environment]::NewLine + [Environment]::NewLine + "用户数据仍在 %APPDATA%\soppty。", 'Soppty', 'OK', 'Information') | Out-Null }
    $Kill = 'ping 127.0.0.1 -n 3 >nul & rmdir /s /q "' + $Target + '"'
    Start-Process -FilePath $env:ComSpec -ArgumentList '/c', $Kill -WindowStyle Hidden | Out-Null
}

if ($Uninstall) {
    try {
        if ([string]::IsNullOrWhiteSpace($Dir)) { $Dir = Split-Path -Parent $SetupPath }
        Uninstall-Soppty -Target $Dir -Quiet:$Silent.IsPresent
        exit 0
    } catch { Show-Failure $_.Exception.Message; exit 1 }
}

if ($Silent) {
    try {
        if ([string]::IsNullOrWhiteSpace($Dir)) { $Dir = Get-DefaultInstallDir }
        Install-Soppty -Target $Dir -StartMenuFolder 'Soppty' -DesktopShortcut $false | Out-Null
        exit 0
    } catch {
        [IO.File]::WriteAllText((Join-Path $env:TEMP 'soppty-setup-error.txt'), $_.Exception.ToString())
        exit 1
    }
}

[System.Windows.Forms.Application]::EnableVisualStyles()
$Form = New-Object System.Windows.Forms.Form
$Form.Text = "Soppty $Version 安装向导"
$Form.ClientSize = New-Object System.Drawing.Size(640, 470)
$Form.FormBorderStyle = 'FixedDialog'
$Form.MaximizeBox = $false
$Form.MinimizeBox = $false
$Form.StartPosition = 'CenterScreen'
$Form.Font = New-Object System.Drawing.Font('Segoe UI', 9)

$Header = New-Object System.Windows.Forms.Label
$Header.Location = New-Object System.Drawing.Point(22, 16)
$Header.Size = New-Object System.Drawing.Size(596, 28)
$Header.Font = New-Object System.Drawing.Font('Segoe UI', 13, [System.Drawing.FontStyle]::Bold)
$Form.Controls.Add($Header)

$Pages = @()
for ($i = 0; $i -lt 7; $i++) {
    $Panel = New-Object System.Windows.Forms.Panel
    $Panel.Location = New-Object System.Drawing.Point(22, 56)
    $Panel.Size = New-Object System.Drawing.Size(596, 340)
    $Panel.Visible = $false
    $Form.Controls.Add($Panel)
    $Pages += $Panel
}
$script:Page = 0

$WelcomeTitle = New-Object System.Windows.Forms.Label
$WelcomeTitle.Text = '欢迎使用 Soppty 安装向导'
$WelcomeTitle.Location = New-Object System.Drawing.Point(0, 8)
$WelcomeTitle.Size = New-Object System.Drawing.Size(590, 26)
$WelcomeTitle.Font = New-Object System.Drawing.Font('Segoe UI', 11, [System.Drawing.FontStyle]::Bold)
$Pages[0].Controls.Add($WelcomeTitle)
$WelcomeText = New-Object System.Windows.Forms.Label
$WelcomeText.Text = "这个向导会把 Soppty 安装到你的电脑。" + [Environment]::NewLine + [Environment]::NewLine + "Soppty 是一个 SSH、SFTP、端口转发和远程桌面客户端。" + [Environment]::NewLine + "安装程序会创建快捷方式和卸载项，不会安装证书或 MSIX。" + [Environment]::NewLine + [Environment]::NewLine + "点击「下一步」继续。"
$WelcomeText.Location = New-Object System.Drawing.Point(0, 46)
$WelcomeText.Size = New-Object System.Drawing.Size(580, 180)
$Pages[0].Controls.Add($WelcomeText)

$LicenseTitle = New-Object System.Windows.Forms.Label
$LicenseTitle.Text = '许可协议'
$LicenseTitle.Location = New-Object System.Drawing.Point(0, 4)
$LicenseTitle.Size = New-Object System.Drawing.Size(590, 24)
$LicenseTitle.Font = New-Object System.Drawing.Font('Segoe UI', 11, [System.Drawing.FontStyle]::Bold)
$Pages[1].Controls.Add($LicenseTitle)
$LicenseText = New-Object System.Windows.Forms.RichTextBox
$LicenseText.Location = New-Object System.Drawing.Point(0, 30)
$LicenseText.Size = New-Object System.Drawing.Size(588, 244)
$LicenseText.ReadOnly = $true
$LicenseText.ScrollBars = 'Vertical'
$LicenseText.Font = New-Object System.Drawing.Font('Consolas', 8)
try { $LicenseText.Text = [IO.File]::ReadAllText((Join-Path $PayloadDir 'LICENSE')) } catch { $LicenseText.Text = 'Apache License 2.0' }
$Pages[1].Controls.Add($LicenseText)
$Accept = New-Object System.Windows.Forms.CheckBox
$Accept.Text = '我接受许可协议'
$Accept.Location = New-Object System.Drawing.Point(0, 284)
$Accept.Size = New-Object System.Drawing.Size(220, 24)
$Pages[1].Controls.Add($Accept)

$DirTitle = New-Object System.Windows.Forms.Label
$DirTitle.Text = '选择安装位置'
$DirTitle.Location = New-Object System.Drawing.Point(0, 4)
$DirTitle.Size = New-Object System.Drawing.Size(590, 24)
$DirTitle.Font = New-Object System.Drawing.Font('Segoe UI', 11, [System.Drawing.FontStyle]::Bold)
$Pages[2].Controls.Add($DirTitle)
$DirHint = New-Object System.Windows.Forms.Label
$DirHint.Text = '安装程序会复制程序文件、创建快捷方式和卸载项。'
$DirHint.Location = New-Object System.Drawing.Point(0, 34)
$DirHint.Size = New-Object System.Drawing.Size(580, 24)
$Pages[2].Controls.Add($DirHint)
$DirBox = New-Object System.Windows.Forms.TextBox
$DirBox.Location = New-Object System.Drawing.Point(0, 70)
$DirBox.Size = New-Object System.Drawing.Size(470, 26)
$DirBox.Text = Get-DefaultInstallDir
$Pages[2].Controls.Add($DirBox)
$DirBrowse = New-Object System.Windows.Forms.Button
$DirBrowse.Text = '浏览...'
$DirBrowse.Location = New-Object System.Drawing.Point(482, 68)
$DirBrowse.Size = New-Object System.Drawing.Size(104, 30)
$Pages[2].Controls.Add($DirBrowse)
$DirNote = New-Object System.Windows.Forms.Label
$DirNote.Text = '如果有 D 盘，默认是 D:\soppty；否则使用当前用户目录。'
$DirNote.Location = New-Object System.Drawing.Point(0, 112)
$DirNote.Size = New-Object System.Drawing.Size(580, 24)
$DirNote.ForeColor = [System.Drawing.Color]::DimGray
$Pages[2].Controls.Add($DirNote)

$MenuTitle = New-Object System.Windows.Forms.Label
$MenuTitle.Text = '选择开始菜单文件夹'
$MenuTitle.Location = New-Object System.Drawing.Point(0, 4)
$MenuTitle.Size = New-Object System.Drawing.Size(590, 24)
$MenuTitle.Font = New-Object System.Drawing.Font('Segoe UI', 11, [System.Drawing.FontStyle]::Bold)
$Pages[3].Controls.Add($MenuTitle)
$MenuHint = New-Object System.Windows.Forms.Label
$MenuHint.Text = '快捷方式会放到开始菜单里；也可以直接创建桌面快捷方式。'
$MenuHint.Location = New-Object System.Drawing.Point(0, 34)
$MenuHint.Size = New-Object System.Drawing.Size(580, 24)
$Pages[3].Controls.Add($MenuHint)
$MenuBox = New-Object System.Windows.Forms.TextBox
$MenuBox.Location = New-Object System.Drawing.Point(0, 70)
$MenuBox.Size = New-Object System.Drawing.Size(360, 26)
$MenuBox.Text = 'Soppty'
$Pages[3].Controls.Add($MenuBox)
$DesktopCheck = New-Object System.Windows.Forms.CheckBox
$DesktopCheck.Text = '创建桌面快捷方式'
$DesktopCheck.Location = New-Object System.Drawing.Point(0, 116)
$DesktopCheck.Size = New-Object System.Drawing.Size(260, 24)
$DesktopCheck.Checked = $true
$Pages[3].Controls.Add($DesktopCheck)

$ReadyTitle = New-Object System.Windows.Forms.Label
$ReadyTitle.Text = '准备安装'
$ReadyTitle.Location = New-Object System.Drawing.Point(0, 4)
$ReadyTitle.Size = New-Object System.Drawing.Size(590, 24)
$ReadyTitle.Font = New-Object System.Drawing.Font('Segoe UI', 11, [System.Drawing.FontStyle]::Bold)
$Pages[4].Controls.Add($ReadyTitle)
$ReadyText = New-Object System.Windows.Forms.Label
$ReadyText.Location = New-Object System.Drawing.Point(0, 40)
$ReadyText.Size = New-Object System.Drawing.Size(580, 230)
$Pages[4].Controls.Add($ReadyText)

$InstallTitle = New-Object System.Windows.Forms.Label
$InstallTitle.Text = '正在安装'
$InstallTitle.Location = New-Object System.Drawing.Point(0, 4)
$InstallTitle.Size = New-Object System.Drawing.Size(590, 24)
$InstallTitle.Font = New-Object System.Drawing.Font('Segoe UI', 11, [System.Drawing.FontStyle]::Bold)
$Pages[5].Controls.Add($InstallTitle)
$InstallText = New-Object System.Windows.Forms.Label
$InstallText.Text = '正在复制文件并创建快捷方式...'
$InstallText.Location = New-Object System.Drawing.Point(0, 50)
$InstallText.Size = New-Object System.Drawing.Size(580, 24)
$Pages[5].Controls.Add($InstallText)
$Progress = New-Object System.Windows.Forms.ProgressBar
$Progress.Location = New-Object System.Drawing.Point(0, 90)
$Progress.Size = New-Object System.Drawing.Size(580, 20)
$Progress.Style = 'Marquee'
$Progress.MarqueeAnimationSpeed = 30
$Pages[5].Controls.Add($Progress)

$FinishTitle = New-Object System.Windows.Forms.Label
$FinishTitle.Text = '安装完成'
$FinishTitle.Location = New-Object System.Drawing.Point(0, 4)
$FinishTitle.Size = New-Object System.Drawing.Size(590, 24)
$FinishTitle.Font = New-Object System.Drawing.Font('Segoe UI', 11, [System.Drawing.FontStyle]::Bold)
$Pages[6].Controls.Add($FinishTitle)
$FinishText = New-Object System.Windows.Forms.Label
$FinishText.Location = New-Object System.Drawing.Point(0, 44)
$FinishText.Size = New-Object System.Drawing.Size(580, 160)
$Pages[6].Controls.Add($FinishText)
$LaunchCheck = New-Object System.Windows.Forms.CheckBox
$LaunchCheck.Text = '完成后启动 Soppty'
$LaunchCheck.Location = New-Object System.Drawing.Point(0, 214)
$LaunchCheck.Size = New-Object System.Drawing.Size(260, 24)
$LaunchCheck.Checked = $true
$Pages[6].Controls.Add($LaunchCheck)

$Back = New-Object System.Windows.Forms.Button
$Back.Text = '上一步'
$Back.Location = New-Object System.Drawing.Point(340, 410)
$Back.Size = New-Object System.Drawing.Size(90, 32)
$Form.Controls.Add($Back)
$Next = New-Object System.Windows.Forms.Button
$Next.Text = '下一步'
$Next.Location = New-Object System.Drawing.Point(440, 410)
$Next.Size = New-Object System.Drawing.Size(90, 32)
$Form.Controls.Add($Next)
$Cancel = New-Object System.Windows.Forms.Button
$Cancel.Text = '取消'
$Cancel.Location = New-Object System.Drawing.Point(540, 410)
$Cancel.Size = New-Object System.Drawing.Size(76, 32)
$Cancel.DialogResult = 'Cancel'
$Form.Controls.Add($Cancel)
$Form.AcceptButton = $Next
$Form.CancelButton = $Cancel

function Show-Page([int]$Index) {
    $script:Page = $Index
    for ($i = 0; $i -lt $Pages.Count; $i++) { $Pages[$i].Visible = ($i -eq $Index) }
    $Back.Enabled = ($Index -ge 1 -and $Index -le 4)
    $Next.Enabled = $true
    if ($Index -eq 0) { $Header.Text = 'Soppty 安装向导'; $Next.Text = '下一步' }
    elseif ($Index -eq 1) { $Header.Text = '许可协议'; $Next.Text = '下一步'; $Next.Enabled = $Accept.Checked }
    elseif ($Index -eq 2) { $Header.Text = '选择安装位置'; $Next.Text = '下一步' }
    elseif ($Index -eq 3) { $Header.Text = '选择开始菜单文件夹'; $Next.Text = '下一步' }
    elseif ($Index -eq 4) {
        $Header.Text = '准备安装'; $Next.Text = '安装'
        $ReadyText.Text = '安装目录：' + [Environment]::NewLine + $DirBox.Text + [Environment]::NewLine + [Environment]::NewLine + '开始菜单文件夹：' + $MenuBox.Text + [Environment]::NewLine + '创建桌面快捷方式：' + $(if ($DesktopCheck.Checked) { '是' } else { '否' })
    }
    elseif ($Index -eq 5) { $Header.Text = '正在安装'; $Next.Text = '安装'; $Next.Enabled = $false; $Back.Enabled = $false; $Cancel.Enabled = $false }
    elseif ($Index -eq 6) {
        $Header.Text = '安装完成'; $Next.Text = '完成'
        $FinishText.Text = 'Soppty 已安装到：' + [Environment]::NewLine + $DirBox.Text + [Environment]::NewLine + [Environment]::NewLine + '点击「完成」关闭安装程序。勾选下面的选项后，程序会在安装窗口关闭后启动。'
    }
}

$Accept.Add_CheckedChanged({ if ($Pages[1].Visible) { $Next.Enabled = $Accept.Checked } })
$DirBrowse.Add_Click({
    $Dialog = New-Object System.Windows.Forms.FolderBrowserDialog
    $Dialog.Description = '选择 Soppty 安装目录'
    $Dialog.ShowNewFolderButton = $true
    if (Test-Path -LiteralPath $DirBox.Text) { $Dialog.SelectedPath = $DirBox.Text }
    if ($Dialog.ShowDialog($Form) -eq 'OK') { $DirBox.Text = $Dialog.SelectedPath }
})
$Back.Add_Click({ if ($script:Page -gt 0 -and $script:Page -le 4) { Show-Page ($script:Page - 1) } })
$Next.Add_Click({
    try {
        if ($script:Page -eq 0) { Show-Page 1 }
        elseif ($script:Page -eq 1) {
            if (-not $Accept.Checked) { Show-Failure '请先接受许可协议。'; return }
            Show-Page 2
        }
        elseif ($script:Page -eq 2) { $DirBox.Text = Normalize-InstallDir $DirBox.Text; Show-Page 3 }
        elseif ($script:Page -eq 3) {
            if ([string]::IsNullOrWhiteSpace($MenuBox.Text)) { throw '开始菜单文件夹名称不能为空。' }
            $MenuBox.Text = $MenuBox.Text.Trim(); Show-Page 4
        }
        elseif ($script:Page -eq 4) {
            Show-Page 5
            [System.Windows.Forms.Application]::DoEvents()
            $script:InstalledExe = Install-Soppty -Target $DirBox.Text -StartMenuFolder $MenuBox.Text -DesktopShortcut $DesktopCheck.Checked
            Show-Page 6
        }
        elseif ($script:Page -eq 6) {
            if ($LaunchCheck.Checked -and -not [string]::IsNullOrWhiteSpace($LaunchFile) -and -not [string]::IsNullOrWhiteSpace($script:InstalledExe)) {
                [IO.File]::WriteAllText($LaunchFile, $script:InstalledExe)
            }
            $Form.Close()
        }
    } catch {
        if ($script:Page -eq 4 -or $script:Page -eq 5) { Show-Page 4 }
        Show-Failure $_.Exception.Message
    }
})

Show-Page 0
[void]$Form.ShowDialog()
