package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"strconv"
	"time"

	"boogle-engine/internal/consul"
	"boogle-engine/internal/discovery"
	"boogle-engine/internal/health"
)

const (
	leaveTimeout = 5 * time.Second
	leaveGrace   = 3 * time.Second
)

var errNoAdvertise = errors.New("-consul needs -advertise: the host:port other machines reach this worker at")

type discoveryConfig struct {
	agentURL  string
	advertise string
}

type advertisedAddress struct {
	host string
	port int
}

func parseAdvertise(setting string) (advertisedAddress, error) {
	host, rawPort, err := net.SplitHostPort(setting)
	if err != nil {
		return advertisedAddress{}, fmt.Errorf("-advertise %q: %w", setting, err)
	}
	port, err := strconv.Atoi(rawPort)
	if err != nil || port < 1 || port > 65535 {
		return advertisedAddress{}, fmt.Errorf("-advertise %q: port must be 1-65535", setting)
	}
	if host == "" {
		host, err = firstLANAddress()
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsUnspecified() {
		return advertisedAddress{}, fmt.Errorf("-advertise %q: other machines cannot reach an unspecified address", setting)
	}
	return advertisedAddress{host: host, port: port}, err
}

func firstLANAddress() (string, error) {
	addresses, err := net.InterfaceAddrs()
	if err != nil {
		return "", fmt.Errorf("list network addresses: %w", err)
	}
	for _, address := range addresses {
		network, ok := address.(*net.IPNet)
		if ok && network.IP.To4() != nil && !network.IP.IsLoopback() && !network.IP.IsLinkLocalUnicast() {
			return network.IP.String(), nil
		}
	}
	return "", errors.New("-advertise: no non-loopback IPv4 address to advertise; give the host explicitly")
}

type presence struct {
	announcer *discovery.Announcer
	health    *health.Handler
}

func newPresence(config workerConfig, probes *health.Handler) (presence, error) {
	if config.discovery.agentURL == "" {
		return presence{health: probes}, nil
	}
	address, err := parseAdvertise(config.discovery.advertise)
	if err != nil {
		return presence{}, err
	}
	agent, err := consul.NewAgent(config.discovery.agentURL, os.Getenv(consul.TokenEnvironmentVariable))
	if err != nil {
		return presence{}, err
	}
	announcer, err := discovery.NewAnnouncer(agent, instancesOf(config, address), discovery.DefaultRefreshInterval)
	if err != nil {
		return presence{}, err
	}
	slog.Info("[DISCOVERY] enabled", "registry", agent.Describe(), "advertise", net.JoinHostPort(address.host, strconv.Itoa(address.port)))
	return presence{announcer: &announcer, health: probes}, nil
}

func instancesOf(config workerConfig, address advertisedAddress) []discovery.Instance {
	instances := make([]discovery.Instance, 0, len(config.roles))
	for _, assigned := range config.roles {
		instances = append(instances, discovery.Instance{
			Role:      string(assigned),
			Node:      config.node,
			Host:      address.host,
			Port:      address.port,
			ReadyPath: health.ReadyPathPrefix + string(assigned),
			Roles:     config.roles.String(),
		})
	}
	return instances
}

func (worker presence) join(ctx context.Context) <-chan struct{} {
	done := make(chan struct{})
	if worker.announcer == nil {
		close(done)
		return done
	}
	go func() {
		defer close(done)
		worker.announcer.Run(ctx)
	}()
	return done
}

func (worker presence) leave() {
	worker.health.Drain()
	if worker.announcer == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), leaveTimeout)
	defer cancel()
	if err := worker.announcer.Leave(ctx); err != nil {
		slog.Warn("[DISCOVERY] leave incomplete; the registry reaps the rest", "error", err)
	}
	slog.Info("[DISCOVERY] waiting for the gateway to drop this worker", "grace", leaveGrace)
	time.Sleep(leaveGrace)
}
