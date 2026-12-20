# SPDX-License-Identifier: MPL-2.0
# Run with the two timing executables in the current directory.
$ErrorActionPreference = 'Stop'
$csv = Join-Path (Get-Location) 'local-results.csv'
if (Test-Path -LiteralPath $csv) { throw 'A previous local-results.csv already exists.' }
'tag,trial,delay,actual,rate,periodMs,capacity,capacityMs,medianIntervalMs,maxIntervalMs,burst,frames,packets,discontinuities,badTimestamp,gapFrames,regressions,valid,elapsed' |
    Set-Content -LiteralPath $csv -Encoding Ascii
foreach ($trial in 1..5) {
    $order = if ($trial % 2 -eq 0) { 'pr', 'main' } else { 'main', 'pr' }
    foreach ($delay in 0, 50, 85, 130, 200) {
        foreach ($tag in $order) {
            $line = & ".\timing-$tag.exe" $delay
            if ($LASTEXITCODE -ne 0 -or ($line -split ',').Count -ne 17) {
                throw "Test failed on trial $trial for $tag and $delay ms. $line"
            }
            "$tag,$trial,$line" | Add-Content -LiteralPath $csv -Encoding Ascii
        }
    }
}
Write-Output "Results saved in $csv"
