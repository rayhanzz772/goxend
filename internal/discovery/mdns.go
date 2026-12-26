package discovery

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/grandcat/zeroconf"
)

const ServiceType = "_gobridge._tcp"

// Advertiser announces the service via mDNS/DNS-SD. Failure is never fatal.
type Advertiser interface {
	Start(ctx context.Context) error
	Close()
}

type zeroconfAdvertiser struct {
	instance string
	port     int
	txt      []string
	logger   *slog.Logger
	server   *zeroconf.Server
}

func NewZeroconf(instance string, port int, version string, logger *slog.Logger) *zeroconfAdvertiser {
	return &zeroconfAdvertiser{
		instance: instance,
		port:     port,
		txt:      []string{"app=GoBridge", "version=" + version},
		logger:   logger,
	}
}

func (a *zeroconfAdvertiser) Start(ctx context.Context) error {
	server, err := zeroconf.Register(a.instance, ServiceType, "local.", a.port, a.txt, nil)
	if err != nil {
		return fmt.Errorf("mdns register: %w", err)
	}
	a.server = server
	go func() {
		<-ctx.Done()
		a.Close()
	}()
	a.logger.Info("mdns advertising", "service", ServiceType+".local.", "instance", a.instance, "port", a.port)
	return nil
}

func (a *zeroconfAdvertiser) Close() {
	if a.server != nil {
		a.server.Shutdown()
		a.server = nil
	}
}
