package main

import (
	"fmt"
	"getCapcha/handler"
	"os"

	pb "getCapcha/proto"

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
	// Create service
	service := micro.NewService("go.micro.srv.getCaptcha",
		micro.Address(":9000"),
		micro.Registry(consulConfig),
		micro.Version("latest"),
	)

	// Initialize service
	service.Init()

	// Register handler
	pb.RegisterGetCapchaServiceHandler(service.Server(), handler.New())

	// Run service
	if err := service.Run(); err != nil {
		panic(err)
	}

	fmt.Println("GetCapcha service started on :8801")
}
