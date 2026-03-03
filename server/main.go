package main

import (
	"fmt"
	pb "grpc-server-stream-example/pkg/proto"
	"log"
	"net"
	"time"

	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedNumberServiceServer
}

func (s *server) GenerateNumbers(req *pb.NumberRequest, stream pb.NumberService_GenerateNumbersServer) error {
	max := req.GetMax()
	for i := int32(1); i <= max; i++ {
		res := &pb.NumberResponse{
			Number: i,
		}

		if err := stream.Send(res); err != nil {
			return err
		}
		time.Sleep(1 * time.Second)
	}
	return nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("fail to listen %v", err)
	}

	grpcServer := grpc.NewServer()

	pb.RegisterNumberServiceServer(grpcServer, &server{})

	fmt.Println("server is running...")

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("fail to serve %v", err)
	}
}
