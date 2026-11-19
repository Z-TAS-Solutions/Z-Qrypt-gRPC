package znode

import (
	"context"
	"log"
	"strings"

	"github.com/Z-TAS-Solutions/Z-QryptGIN/internal/app/service/zcore"
	"github.com/Z-TAS-Solutions/Z-QryptGIN/internal/pkg/zcoreproto"
)

type ZCoreNode struct {
	zcoreproto.UnimplementedZCoreServiceServer
	zcoreproto.UnimplementedZNodeControllerServer
	EventChannel chan zcore.ZEvent
}

func (s *ZCoreNode) StartEnrollment(ctx context.Context, req *zcoreproto.EnrollmentRequest) (*zcoreproto.EnrollmentResponse, error) {
	CleanUID := strings.TrimSpace(req.UserId)

	if CleanUID == "" || strings.EqualFold(CleanUID, "cancel") {
		log.Println("[ZCoreNode] Empty UserID received.")
		s.EventChannel <- zcore.ZEvent{
			Type:    zcore.ZHubTrigger,
			Payload: "",
		}
		return &zcoreproto.EnrollmentResponse{
			Accepted: true,
			Message:  "Enrollment cancelled.",
		}, nil
	}

	log.Printf("[ZCoreNode] StartEnrollment requested for UserID: %s", CleanUID)

	s.EventChannel <- zcore.ZEvent{
		Type:    zcore.ZHubTrigger,
		Payload: CleanUID,
	}

	return &zcoreproto.EnrollmentResponse{
		Accepted: true,
		Message:  "Node enrollment initiated for user " + CleanUID,
	}, nil
}

func (s *ZCoreNode) Ping(ctx context.Context, req *zcoreproto.PingRequest) (*zcoreproto.PingResponse, error) {
	log.Printf("Node received Ping from Hub: %s", req.Message)
	return &zcoreproto.PingResponse{Reply: "Node is active!"}, nil
}
