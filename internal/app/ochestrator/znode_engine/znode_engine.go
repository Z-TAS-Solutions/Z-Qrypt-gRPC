package znode_engine

import (
	"log"
	"net"
	"strings"
	"time"

	"github.com/Z-TAS-Solutions/Z-QryptGIN/internal/app/service/zclient_handler"
	"github.com/Z-TAS-Solutions/Z-QryptGIN/internal/app/service/zcore"
	"github.com/Z-TAS-Solutions/Z-QryptGIN/internal/app/service/znode_controller"
	"github.com/Z-TAS-Solutions/Z-QryptGIN/internal/app/service/znode_remote"
	"github.com/Z-TAS-Solutions/Z-QryptGIN/internal/pkg/zcoreproto"
	"github.com/Z-TAS-Solutions/Z-QryptGIN/internal/pkg/zscanproto"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/recovery"
	"google.golang.org/grpc"
)

func RunZCoreWHub(nodeID, nodeAddr, nodePubIP, hubAddr string) {

	eventQueue := make(chan zcore.ZEvent, 200)

	go znode_controller.RunZCoreNode(nodeAddr, eventQueue)

	ZCoreService := &zcore.ZCoreService{}

	if hubAddr != "" {
		zclient_handler.RunZClientHandlerEx(ZCoreService, nodeID, nodeAddr, nodePubIP, hubAddr)
	} else {
		log.Println("[ZNodeEngine] No REMOTE_GRPC_SERVER configured; running in standalone local mode.")
		zclient_handler.RunZClientHandler(ZCoreService)
	}

	go ZCoreService.ZCoreEngine(eventQueue)

	for {
		select {
		case event := <-eventQueue:
			log.Printf("Received gRPC event: %v", event.Type)

			switch event.Type {
			case zcore.ZPiTrigger:
				stream, ok := event.Payload.(zscanproto.ZPiController_ToFEventStreamClient)
				if !ok {
					log.Println("Error: Payload was not a ToF stream client!")
					continue
				}

				ZCoreService.Mu.Lock()
				isEnrollment := ZCoreService.EnrollmentPending
				userID := ZCoreService.PendingUserID
				if isEnrollment {
					ZCoreService.EnrollmentPending = false
				}
				ZCoreService.Mu.Unlock()

				if isEnrollment {
					go ZCoreService.HandleEnrollSession(userID, stream)
				} else {
					go ZCoreService.HandleFusionSession(stream)
				}

			case zcore.ZHubTrigger:
				userID, ok := event.Payload.(string)
				if !ok {
					log.Println("Error: Enrollment payload was not a string!")
					continue
				}

				ZCoreService.Mu.Lock()
				if userID == "" || strings.EqualFold(userID, "cancel") {
					log.Println("[ZNodeEngine] Empty User ID or cancel received. Enrollment cancelled..")
					ZCoreService.EnrollmentPending = false
					ZCoreService.PendingUserID = ""
				} else {
					log.Printf("[ZNodeEngine] Enrollment armed for User: %s", userID)
					ZCoreService.EnrollmentPending = true
					ZCoreService.PendingUserID = userID
				}
				ZCoreService.Mu.Unlock()
			}

		default:
			time.Sleep(time.Microsecond * 10)
		}
	}

}

func RunZCoreRemote() {
	for {
		log.Println("[ZCoreHub] Attempting to start Z-Qrypt GRPC Server on :50051...")

		listener, err := net.Listen("tcp", ":50051")
		if err != nil {
			log.Printf("[ZCoreHub] Failed to listen: %v. Retrying in 5 seconds...", err)
			time.Sleep(5 * time.Second)
			continue
		}

		opts := []grpc.ServerOption{
			grpc.ChainUnaryInterceptor(
				recovery.UnaryServerInterceptor(),
			),
		}

		zcoreprotoHub := grpc.NewServer(opts...)

		hub := &znode_remote.ZCoreHub{
			Nodes: make(map[string]string),
		}
		zcoreproto.RegisterZCoreServiceServer(zcoreprotoHub, hub)
		zcoreproto.RegisterZNodeControllerServer(zcoreprotoHub, hub)

		log.Println("[ZCoreHub] Z-Qrypt GRPC Server Running...")

		if err := zcoreprotoHub.Serve(listener); err != nil {
			log.Printf("[ZCoreHub] Server crashed or stopped: %v", err)
		}

		log.Println("[ZCoreHub] Restarting server in 5 seconds...")
		time.Sleep(5 * time.Second)
	}
}
