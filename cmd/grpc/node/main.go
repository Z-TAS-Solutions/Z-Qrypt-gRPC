package main

import (
	"log"
	"os"

	"github.com/Z-TAS-Solutions/Z-QryptGIN/internal/app/ochestrator/znode_engine"
	"github.com/Z-TAS-Solutions/Z-QryptGIN/internal/pkg/utils"
)

func main() {
	NodeIP, err := utils.GetPublicIP()
	if err != nil {
		log.Println("[ZNode] Warning: Failed to retrieve Public IP, defaulting to 127.0.0.1")
		NodeIP = "127.0.0.1"
	}

	nodeID := "ZTAS@0001"
	nodeAddr := "localhost:50052"

	hubAddr := os.Getenv("REMOTE_GRPC_SERVER")

	znode_engine.RunZCoreWHub(nodeID, nodeAddr, NodeIP, hubAddr)
}
