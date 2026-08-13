package bootstrap

import (
	"fmt"
	"log"
	"net"

	"campusmart/pkg/config"
	"campusmart/pkg/metainfo"
	"campusmart/pkg/nacos"

	"github.com/cloudwego/kitex/client"
	"github.com/cloudwego/kitex/pkg/rpcinfo"
	"github.com/cloudwego/kitex/server"
)

func ServerAddr(port int) (*net.TCPAddr, error) {
	return net.ResolveTCPAddr("tcp", fmt.Sprintf(":%d", port))
}

func NewServerOptions(serviceName string, port int) ([]server.Option, error) {
	addr, err := ServerAddr(port)
	if err != nil {
		return nil, err
	}
	opts := []server.Option{
		server.WithServiceAddr(addr),
		server.WithServerBasicInfo(&rpcinfo.EndpointBasicInfo{ServiceName: serviceName}),
	}
	opts = append(opts, metainfo.ServerOptions()...)

	ncfg := config.LoadNacos()
	if ncfg.Enabled {
		r, err := nacos.NewRegistry(ncfg)
		if err != nil {
			return nil, fmt.Errorf("nacos registry: %w", err)
		}
		opts = append(opts, server.WithRegistry(r))
		log.Printf("[%s] register to nacos %s ns=%s", serviceName, ncfg.ServerAddr, ncfg.Namespace)
	}
	return opts, nil
}

func NewClientOptions(serviceName string, directAddr string) ([]client.Option, error) {
	opts := []client.Option{
		client.WithClientBasicInfo(&rpcinfo.EndpointBasicInfo{ServiceName: serviceName + "-client"}),
	}
	opts = append(opts, metainfo.ClientOptions()...)

	ncfg := config.LoadNacos()
	if ncfg.Enabled && directAddr == "" {
		ro, err := nacos.NewResolverOption(ncfg)
		if err != nil {
			return nil, err
		}
		opts = append(opts, ro)
		return opts, nil
	}
	if directAddr == "" {
		return nil, fmt.Errorf("no nacos and no direct addr for %s", serviceName)
	}
	opts = append(opts, client.WithHostPorts(directAddr))
	return opts, nil
}
