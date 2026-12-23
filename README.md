# Z-Qrypt-gRPC

gRPC orchestration layer for the Z-TAS biometric node stack (`github.com/Z-TAS-Solutions/Z-QryptGIN`). Connects the edge scanner hardware, fusion capture engine, local crypto IPC core, and an optional remote hub.

## Architecture

A running edge node (`cmd/grpc/node`) coordinates four pieces:

- **ZPi (`ZPiController`)** - Raspberry Pi / scanner controller over TCP (`ZTAS` on the network by default). Streams ToF sensor triggers and handles camera/LED state.
- **ZFusion (`FusionCaptureService`)** - Biometric capture and bitstream extraction engine.
- **ZIPC (`CrypticService`)** - Local template encryption, storage, and matching over IPC.
- **ZCore Hub (`ZCoreService` / `ZNodeController`)** - Optional remote hub for node registration, pings, 2FA requests, and remote enrollment triggers. If `REMOTE_GRPC_SERVER` is unset, the node runs in standalone local mode.


<img width="907" height="366" alt="image" src="https://github.com/user-attachments/assets/7e9f7577-4959-4221-a89e-c3a631800d73" />

## Project Layout

```
api/proto/                 Protobuf definitions (zcore, zfusion, zipc, ZScanProto)
cmd/
  grpc/node/main.go        Edge node entry point
  grpc/remote/main.go      Remote hub server entry point
  zenroll/main.go          CLI to arm or cancel enrollment on a node
configs/
  envoy.yaml               Envoy gRPC-Web proxy
  dev.env                  Development environment variables
internal/
  app/ochestrator/         Node and hub lifecycle engines
  app/service/             gRPC clients, servers, monitors, and core state machine
  pkg/ipc/                 Windows named pipe / Linux Unix socket helpers
  pkg/*proto/              Generated Go protobuf bindings
```

## Prerequisites

- Go `1.26.0`+
- Running instances of the downstream services when testing a full node flow (ZPi scanner, ZFusion engine, and ZIPC service).

## Build

```sh
go build -o znode ./cmd/grpc/node
go build -o zhub ./cmd/grpc/remote
go build -o zenroll ./cmd/zenroll
```

On Windows, append `.exe` if you want native executable names (`znode.exe`, `zenroll.exe`).

## Running

### 1. Remote Hub (optional)

Starts the central gRPC server for node registration and control.

```sh
# Optional: override bind address (defaults to :50051)
export HUB_GRPC_ADDR=":50051"

go run ./cmd/grpc/remote
```

### 2. Edge Node

Loads `.env` from the working directory if present, resolves public IP (falls back to local host), listens for `ZNodeController` requests on `:50052`, and dials ZPi, ZFusion, and ZIPC.

```sh
# Optional: connect to a remote hub. omit for standalone local mode
export REMOTE_GRPC_SERVER="127.0.0.1:50051"

go run ./cmd/grpc/node
```

### 3. Enrollment CLI (`zenroll`)

Arms the next hand scan on a node to enroll a specific user ID, or cancels a pending enrollment. This is mainly for local testing purposes or demos.

```sh
# Arm enrollment on default node (127.0.0.1:50052)
./zenroll <user_id>

# Target a specific node address, based on naming it could be just ZTAS01, ZTAS02
./zenroll <user_id> 192.168.1.50:50052

# Cancel pending enrollment
./zenroll cancel
```

## gRPC-Web Proxy (Envoy)

`configs/envoy.yaml` configures Envoy to expose gRPC-Web and forward traffic to the remote gRPC hub.

```sh
envoy -c configs/envoy.yaml
```

## Protobuf Services

| File | Services | Purpose |
| --- | --- | --- |
| `api/proto/zcore.proto` | `ZCoreService`, `ZNodeController`, `ZEdgeTelemetryService`, `ZScannerManager` | Hub registration, 2FA, enrollment, telemetry, scanner provisioning |
| `api/proto/zfusion.proto` | `FusionCaptureService` | Streaming ROI and biometric fusion capture |
| `api/proto/zipc.proto` | `CrypticService`, `PingService` | Local IPC template encryption, decryption, and matching |
| `api/proto/ZScanProto.proto` | `ZPiController` | ToF event stream, camera, and LED control |
