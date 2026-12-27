package main

import (
	"email/handler"
	pb "email/proto"
	"os"

	"go-micro.dev/v6"
	"go-micro.dev/v6/registry"
	"go-micro.dev/v6/registry/consul"
)

func main() {
	addr := os.Getenv("CONSUL_ADDR")

	if addr == "" {
		addr = "127.0.0.1:8500"
	}

	consulConfig := consul.NewConsulRegistry(
		registry.Addrs(addr),
	)

	service := micro.NewService("go.micro.srv.email",
		micro.Address(":9001"),
		micro.Registry(consulConfig),
		micro.Version("latest"),
	)

	// Initialize service
	service.Init()

	// Register handler
	pb.RegisterEmailServiceHandler(service.Server(), handler.New())

	// Run service
	err := service.Run()
	if err != nil {
		panic(err)
	}
}
