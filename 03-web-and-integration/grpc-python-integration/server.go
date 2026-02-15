package main

import (
	"context"
	"fmt"
	"log"
	"net"

	"google.golang.org/grpc"

	pb "golang-interview-practice/03-web-and-integration/grpc-python-integration"
)

type server struct {
	pb.UnimplementedUserServiceServer
	users map[string]*pb.User
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterUserServiceServer(s, &server{
		users: make(map[string]*pb.User),
	})

	log.Printf("Server listening on :50051")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}

func (s *server) GetUser(ctx context.Context, req *pb.UserRequest) (*pb.User, error) {
	user, ok := s.users[req.Id]
	if !ok {
		return nil, fmt.Errorf("user not found: %s", req.Id)
	}
	return user, nil
}

func (s *server) CreateUser(ctx context.Context, user *pb.User) (*pb.User, error) {
	s.users[user.Id] = user
	return user, nil
}

func (s *server) StreamUsers(req *pb.UserRequest, stream pb.UserService_StreamUsersServer) error {
	for _, user := range s.users {
		if err := stream.Send(user); err != nil {
			return err
		}
	}
	return nil
}

func (s *server) StreamCreateUser(stream pb.UserService_StreamCreateUserServer) error {
	for {
		user, err := stream.Recv()
		if err != nil {
			break
		}
		s.users[user.Id] = user
		stream.Send(user)
	}
	return nil
}
