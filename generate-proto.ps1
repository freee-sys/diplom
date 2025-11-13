# Скрипт для генерации Go-кода из protobuf схем
$PROTOC_INCLUDE = "C:\Program Files\protoc\include"

if (-not (Test-Path $PROTOC_INCLUDE)) {
    Write-Error "protoc include directory not found at $PROTOC_INCLUDE"
    exit 1
}

protoc `
    --proto_path="$PROTOC_INCLUDE" `
    --proto_path=./proto `
    --go_out=./core-service `
    --go-grpc_out=./core-service `
    proto/virtual_ne.proto

if ($LASTEXITCODE -eq 0) {
    Write-Host "Protobuf code generated successfully!" -ForegroundColor Green
} else {
    Write-Error "Failed to generate protobuf code"
    exit 1
}

