package main

import (
	"os"
	"user/handler"
	pb "user/proto"

	"go-micro.dev/v6"
	"go-micro.dev/v6/registry"
	"go-micro.dev/v6/registry/consul"
)

func main() {
	addr := os.Getenv("CONSUL_ADDR")

	if addr == "" {
		addr = "127.0.0.1:8500"
	}

	consulConfig := consul.NewConsulRegistry(registry.Addrs(addr))

	service := micro.NewService("user-service",
		micro.Address(":9002"),
		micro.Version("latest"),
		micro.Registry(consulConfig))

	// Initialize service
	service.Init()

	// Register handler
	pb.RegisterUserServiceHandler(service.Server(), handler.New())

	// Run service
	service.Run()
}
