package rpc

import (
	"go-micro.dev/v6/client"
	"go-micro.dev/v6/registry"
	"go-micro.dev/v6/registry/consul"

	Email "email/proto"
	getCapcha "getCapcha/proto"

	user "user/proto"
)

var (
	GetcapchaRPC getCapcha.GetCapchaService
	EmailRPC     Email.EmailService
	UserRPC      user.UserService
)

func init() {
	reg := consul.NewConsulRegistry(registry.Addrs("consul-service:8500"))
	dc := client.NewClient(
		client.Registry(reg),
	)

	GetcapchaRPC = getCapcha.NewGetCapchaService("go.micro.srv.getCaptcha", dc)
	EmailRPC = Email.NewEmailService("go.micro.srv.email", dc)
	UserRPC = user.NewUserService("user-service", dc)
}
