package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"time"

	pb "grpc-server-stream-example/pkg/proto"

	"google.golang.org/grpc"
)

const timeOut = time.Second * 5

func main() {
	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())

	if err != nil {
		log.Fatalf("Connectin faild... %v", err)
	}

	defer conn.Close()

	client := pb.NewNumberServiceClient(conn)

	req := &pb.NumberRequest{
		Max: 10,
	}

	stream, err := client.GenerateNumbers(context.Background(), req)

	if err != nil {
		log.Fatalf("error calling generate numbers %v", err)
	}

	for {
		res, err := stream.Recv()

		if err == io.EOF {
			break
		}

		if err != nil {
			log.Fatalf("error receive stream %v", err)
		}

		fmt.Println("received : ", res.Number)
	}
}
