package nacos

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"

	"campusmart/pkg/config"

	"github.com/cloudwego/kitex/client"
	"github.com/cloudwego/kitex/pkg/registry"
	nacosregistry "github.com/kitex-contrib/registry-nacos/registry"
	"github.com/kitex-contrib/registry-nacos/resolver"
	"github.com/nacos-group/nacos-sdk-go/clients"
	"github.com/nacos-group/nacos-sdk-go/clients/naming_client"
	"github.com/nacos-group/nacos-sdk-go/common/constant"
	"github.com/nacos-group/nacos-sdk-go/vo"
)

func newNamingClient(cfg config.NacosConfig) (naming_client.INamingClient, error) {
	host, portStr, err := net.SplitHostPort(cfg.ServerAddr)
	if err != nil {
		return nil, fmt.Errorf("invalid nacos addr %s: %w", cfg.ServerAddr, err)
	}
	port, err := strconv.ParseUint(portStr, 10, 64)
	if err != nil {
		return nil, err
	}
	sc := []constant.ServerConfig{*constant.NewServerConfig(host, port)}
	cc := *constant.NewClientConfig(
		constant.WithNamespaceId(cfg.Namespace),
		constant.WithTimeoutMs(5000),
		constant.WithNotLoadCacheAtStart(true),
		constant.WithLogDir("/tmp/nacos/log"),
		constant.WithCacheDir("/tmp/nacos/cache"),
		constant.WithLogLevel("warn"),
	)
	return clients.NewNamingClient(vo.NacosClientParam{
		ClientConfig:  &cc,
		ServerConfigs: sc,
	})
}

func NewRegistry(cfg config.NacosConfig) (registry.Registry, error) {
	cli, err := newNamingClient(cfg)
	if err != nil {
		return nil, err
	}
	return nacosregistry.NewNacosRegistry(cli, nacosregistry.WithGroup(cfg.Group)), nil
}

func NewResolverOption(cfg config.NacosConfig) (client.Option, error) {
	cli, err := newNamingClient(cfg)
	if err != nil {
		return client.Option{}, err
	}
	r := resolver.NewNacosResolver(cli, resolver.WithGroup(cfg.Group))
	return client.WithResolver(r), nil
}

func LocalIP() string {
	if ip := os.Getenv("POD_IP"); ip != "" {
		return ip
	}
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return "127.0.0.1"
	}
	defer conn.Close()
	return strings.Split(conn.LocalAddr().String(), ":")[0]
}
