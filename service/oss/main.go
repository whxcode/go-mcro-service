package main

import (
	"fmt"
	"os"
	"oss/handler"
	pb "oss/proto"

	"go-micro.dev/v6"
	"go-micro.dev/v6/registry"
	"go-micro.dev/v6/registry/consul"
)

func main() {
	addr := os.Getenv("CONSUL_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8500"
	}

	fmt.Println("addr:", addr)

	consul := consul.NewConsulRegistry(registry.Addrs(addr))
	service := micro.NewService("oss-service",
		micro.Address(":9003"),
		micro.Registry(consul),
		micro.Version("latest"),
	)

	// Initialize service
	service.Init()

	// Register handler
	pb.RegisterOssHandler(service.Server(), handler.New())

	// Run service
	service.Run()
}
