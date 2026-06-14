package main

import (
	"os"

	"github.com/Z-TAS-Solutions/Z-QryptGIN/internal/app/ochestrator/znode_engine"
)

func main() {
	nodeID := "ZTAS@0001"
	nodeAddr := "localhost:50052"

	hubAddr := os.Getenv("REMOTE_GRPC_SERVER")

	znode_engine.RunZCoreWHub(nodeID, nodeAddr, hubAddr)
}
