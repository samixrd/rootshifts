[CmdletBinding()]
param(
    [string]$RpcEndpoint = "https://rpc.onyx.testnets.gno.land:443",
    [string]$EvidencePath = (Join-Path (Join-Path $PSScriptRoot "..\evidence\phase1-finalization") `
        ("onyx-readonly-" + [DateTime]::UtcNow.ToString("yyyyMMddTHHmmssfffZ") + ".json")),
    [ValidateRange(1, 120)]
    [int]$TimeoutSec = 20
)

$ErrorActionPreference = "Stop"
$evidenceWritten = $false

function Write-NewEvidence {
    param(
        [Parameter(Mandatory = $true)]
        [string]$Path,
        [Parameter(Mandatory = $true)]
        [string]$Content
    )

    $bytes = (New-Object System.Text.UTF8Encoding($false)).GetBytes($Content)
    $stream = [System.IO.File]::Open(
        $Path,
        [System.IO.FileMode]::CreateNew,
        [System.IO.FileAccess]::Write,
        [System.IO.FileShare]::None
    )
    try {
        $stream.Write($bytes, 0, $bytes.Length)
    }
    finally {
        $stream.Dispose()
    }
}

function Get-PropertyValue {
    param(
        [AllowNull()]
        [object]$InputObject,
        [Parameter(Mandatory = $true)]
        [string]$Name
    )

    if ($null -eq $InputObject) {
        return $null
    }

    $property = $InputObject.PSObject.Properties[$Name]
    if ($null -eq $property) {
        return $null
    }

    return $property.Value
}

function Invoke-HttpRequest {
    param(
        [Parameter(Mandatory = $true)]
        [string]$Uri,
        [Parameter(Mandatory = $true)]
        [ValidateSet("GET", "POST")]
        [string]$Method,
        [string]$Body
    )

    try {
        $arguments = @{
            Uri             = $Uri
            Method          = $Method
            TimeoutSec      = $TimeoutSec
            UseBasicParsing = $true
            ErrorAction     = "Stop"
        }
        if ($Method -eq "POST") {
            $arguments.ContentType = "application/json"
            $arguments.Body = $Body
        }

        $response = Invoke-WebRequest @arguments
        return @{
            StatusCode = [int]$response.StatusCode
            Body       = [string]$response.Content
        }
    }
    catch {
        $webResponse = $_.Exception.Response
        if ($null -eq $webResponse) {
            throw [System.InvalidOperationException]::new(
                "HTTP $Method $Uri failed before receiving a response: $($_.Exception.Message)",
                $_.Exception
            )
        }

        $reader = New-Object System.IO.StreamReader($webResponse.GetResponseStream())
        try {
            $responseBody = $reader.ReadToEnd()
        }
        finally {
            $reader.Dispose()
        }

        return @{
            StatusCode = [int]$webResponse.StatusCode
            Body       = $responseBody
        }
    }
}

function Invoke-AbciProbe {
    param(
        [Parameter(Mandatory = $true)]
        [string]$Name,
        [Parameter(Mandatory = $true)]
        [string]$Path,
        [Parameter(Mandatory = $true)]
        [string]$Data,
        [string]$DataBase64,
        [Parameter(Mandatory = $true)]
        [string]$Height,
        [Parameter(Mandatory = $true)]
        [ValidateSet("success", "failure")]
        [string]$ExpectedOutcome,
        [bool]$ParseJsonData = $true
    )

    if ($PSBoundParameters.ContainsKey("DataBase64")) {
        $encodedData = $DataBase64
        $dataUtf8 = $null
    }
    else {
        $encodedData = [Convert]::ToBase64String([Text.Encoding]::UTF8.GetBytes($Data))
        $dataUtf8 = $Data
    }
    $requestBody = @{
        jsonrpc = "2.0"
        id      = $Name
        method  = "abci_query"
        params  = @{
            path   = $Path
            data   = $encodedData
            height = $Height
            prove  = $true
        }
    } | ConvertTo-Json -Depth 8 -Compress

    $http = Invoke-HttpRequest -Uri $RpcEndpoint -Method "POST" -Body $requestBody
    $outer = $null
    $parseError = $null
    try {
        $outer = $http.Body | ConvertFrom-Json
    }
    catch {
        $parseError = $_.Exception.Message
    }

    $rpcError = Get-PropertyValue -InputObject $outer -Name "error"
    $result = Get-PropertyValue -InputObject $outer -Name "result"
    $abci = Get-PropertyValue -InputObject $result -Name "response"
    $responseBase = Get-PropertyValue -InputObject $abci -Name "ResponseBase"
    $appError = Get-PropertyValue -InputObject $responseBase -Name "Error"
    $responseData = Get-PropertyValue -InputObject $responseBase -Name "Data"
    $decodedData = $null
    $decodedJson = $null
    $decodeStatus = "not_attempted"

    if (-not [string]::IsNullOrEmpty([string]$responseData)) {
        try {
            $decodedData = [Text.Encoding]::UTF8.GetString(
                [Convert]::FromBase64String([string]$responseData)
            )
            $decodeStatus = "utf8_decoded"
            if ($ParseJsonData) {
                $decodedJson = $decodedData | ConvertFrom-Json
                $decodeStatus = "json_decoded"
            }
        }
        catch {
            $decodeStatus = "decode_error: $($_.Exception.Message)"
        }
    }

    $rpcErrorJson = if ($null -ne $rpcError) { $rpcError | ConvertTo-Json -Depth 12 -Compress } else { $null }
    $appErrorJson = if ($null -ne $appError) { $appError | ConvertTo-Json -Depth 12 -Compress } else { $null }
    $resultRecord = [ordered]@{
        name               = $Name
        expected_outcome   = $ExpectedOutcome
        request            = @{
            path            = $Path
            data_utf8       = $dataUtf8
            data_base64     = $encodedData
            requested_height = $Height
            prove           = $true
        }
        http_status        = $http.StatusCode
        jsonrpc_error      = $rpcErrorJson
        response_height    = Get-PropertyValue -InputObject $abci -Name "Height"
        proof              = Get-PropertyValue -InputObject $abci -Name "Proof"
        app_error          = $appErrorJson
        response_data_base64 = $responseData
        decoded_data       = $decodedData
        decoded_json       = $decodedJson
        decode_status      = $decodeStatus
        json_parse_error   = $parseError
        raw_http_body      = $http.Body
    }

    $hasQueryError = ($null -ne $rpcError) -or ($null -ne $appError)
    if ($ExpectedOutcome -eq "success") {
        $resultRecord["check_passed"] = (
            $http.StatusCode -eq 200 -and
            -not $hasQueryError -and
            ($decodeStatus -eq "json_decoded" -or $decodeStatus -eq "utf8_decoded")
        )
    }
    elseif ($Name -eq "malformed-base64") {
        $resultRecord["check_passed"] = ($http.StatusCode -ge 400 -or $hasQueryError -or $null -ne $parseError)
    }
    else {
        $resultRecord["check_passed"] = (
            $http.StatusCode -eq 200 -and
            $null -ne $appErrorJson -and
            $appErrorJson -match "ObjectNotFoundError"
        )
    }

    return $resultRecord
}

try {
    $resolvedEvidencePath = [System.IO.Path]::GetFullPath($EvidencePath)
    $evidenceDirectory = Split-Path -Parent $resolvedEvidencePath
    if (-not (Test-Path -LiteralPath $evidenceDirectory)) {
        New-Item -ItemType Directory -Path $evidenceDirectory -Force | Out-Null
    }
    if (Test-Path -LiteralPath $resolvedEvidencePath) {
        throw "Refusing to overwrite existing evidence file '$resolvedEvidencePath'."
    }

    $statusHttp = Invoke-HttpRequest -Uri "$($RpcEndpoint.TrimEnd('/'))/status" -Method "GET"
    if ($statusHttp.StatusCode -ne 200) {
        throw "Status request returned HTTP $($statusHttp.StatusCode)."
    }

    $status = $statusHttp.Body | ConvertFrom-Json
    $statusResult = Get-PropertyValue -InputObject $status -Name "result"
    $syncInfo = Get-PropertyValue -InputObject $statusResult -Name "sync_info"
    $nodeInfo = Get-PropertyValue -InputObject $statusResult -Name "node_info"
    $height = [string](Get-PropertyValue -InputObject $syncInfo -Name "latest_block_height")
    $chainId = [string](Get-PropertyValue -InputObject $nodeInfo -Name "network")
    if ([string]::IsNullOrWhiteSpace($height) -or [string]::IsNullOrWhiteSpace($chainId)) {
        throw "Status response is missing chain ID or latest block height."
    }
    if ($chainId -ne "onyx-1") {
        throw "Expected Onyx chain ID on '$RpcEndpoint', received '$chainId'."
    }

    $queries = @(
        Invoke-AbciProbe -Name "qpkg" -Path "vm/qpkg_json" `
            -Data "gno.land/r/gnoland/wugnot" -Height $height -ExpectedOutcome "success"
        Invoke-AbciProbe -Name "qobject" -Path "vm/qobject_json" `
            -Data "0a4270b76e39219aa1edf989b9f5930b4dd5fe25:18" -Height $height -ExpectedOutcome "success"
        Invoke-AbciProbe -Name "qtype" -Path "vm/qtype_json" `
            -Data "gno.land/p/nt/grc20/v0.Token" -Height $height -ExpectedOutcome "success"
        Invoke-AbciProbe -Name "qstorage" -Path "vm/qstorage" `
            -Data "gno.land/r/gnoland/wugnot" -Height $height -ExpectedOutcome "success" -ParseJsonData $false
        Invoke-AbciProbe -Name "qstorage-repeat" -Path "vm/qstorage" `
            -Data "gno.land/r/gnoland/wugnot" -Height $height -ExpectedOutcome "success" -ParseJsonData $false
        Invoke-AbciProbe -Name "qeval" -Path "vm/qeval_json" `
            -Data "gno.land/r/gnoland/wugnot.TotalSupply()" -Height $height -ExpectedOutcome "success"
        Invoke-AbciProbe -Name "malformed-base64" -Path "vm/qpkg_json" `
            -Data "unused" -DataBase64 "%%%not-base64%%%" -Height $height -ExpectedOutcome "failure" -ParseJsonData $false
        Invoke-AbciProbe -Name "missing-object" -Path "vm/qobject_json" `
            -Data "0000000000000000000000000000000000000000:1" -Height $height -ExpectedOutcome "failure"
    )

    $qstorageValue = ($queries | Where-Object { $_.name -eq "qstorage" }).decoded_data
    $qstorageRepeatValue = ($queries | Where-Object { $_.name -eq "qstorage-repeat" }).decoded_data
    $qstorageRepeatMatches = $qstorageValue -ceq $qstorageRepeatValue

    $evidence = [ordered]@{
        captured_at_utc = [DateTime]::UtcNow.ToString("o")
        endpoint        = $RpcEndpoint
        status_http     = $statusHttp.StatusCode
        status          = @{
            chain_id            = $chainId
            node_version        = Get-PropertyValue -InputObject $nodeInfo -Name "version"
            build_version       = Get-PropertyValue -InputObject $statusResult -Name "build_version"
            latest_block_height = $height
            latest_block_time   = Get-PropertyValue -InputObject $syncInfo -Name "latest_block_time"
            catching_up         = Get-PropertyValue -InputObject $syncInfo -Name "catching_up"
            raw_http_body       = $statusHttp.Body
        }
        queries         = $queries
        qstorage_repeat_matches = $qstorageRepeatMatches
        passed          = (@($queries | Where-Object { -not $_.check_passed }).Count -eq 0) -and $qstorageRepeatMatches
    }

    $evidenceJson = $evidence | ConvertTo-Json -Depth 40
    Write-NewEvidence -Path $resolvedEvidencePath -Content $evidenceJson
    $evidenceWritten = $true

    Write-Output "status: HTTP $($statusHttp.StatusCode), chain=$chainId, node=$($evidence.status.node_version), build=$($evidence.status.build_version), height=$height"
    foreach ($query in $queries) {
        $appErrorType = ""
        if ($query.app_error) {
            $appErrorType = " app_error=$($query.app_error)"
        }
        $rpcErrorText = ""
        if ($query.jsonrpc_error) {
            $rpcErrorText = " jsonrpc_error=$($query.jsonrpc_error)"
        }
        Write-Output "$($query.name): HTTP $($query.http_status), response_height=$($query.response_height), proof_present=$($null -ne $query.proof), decode=$($query.decode_status), check_passed=$($query.check_passed)$appErrorType$rpcErrorText"
    }
    Write-Output "qstorage_repeat_matches=$qstorageRepeatMatches"
    Write-Output "evidence: $resolvedEvidencePath"

    if (-not $evidence.passed) {
        throw "One or more expected query checks failed; inspect the evidence file."
    }
}
catch {
    $failureMessage = "Onyx read-only probe failed: $($_.Exception.Message)"
    if (-not $evidenceWritten) {
        try {
            $failureDirectory = Split-Path -Parent ([System.IO.Path]::GetFullPath($EvidencePath))
            $failureName = "onyx-readonly-failure-{0}.json" -f [DateTime]::UtcNow.ToString("yyyyMMddTHHmmssfffZ")
            $failurePath = Join-Path $failureDirectory $failureName
            $failureDirectory = Split-Path -Parent $failurePath
            if (-not (Test-Path -LiteralPath $failureDirectory)) {
                New-Item -ItemType Directory -Path $failureDirectory -Force | Out-Null
            }
            $failureEvidence = @{
                captured_at_utc = [DateTime]::UtcNow.ToString("o")
                endpoint        = $RpcEndpoint
                failure         = $failureMessage
            } | ConvertTo-Json -Depth 8
            Write-NewEvidence -Path $failurePath -Content $failureEvidence
            $failureMessage += " Failure evidence: $failurePath"
        }
        catch {
            $failureMessage += " Failure evidence could not be saved: $($_.Exception.Message)"
        }
    }
    [Console]::Error.WriteLine($failureMessage)
    exit 1
}
