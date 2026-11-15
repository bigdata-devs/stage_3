// Package discovery keeps the roles of a worker registered in the service registry while the
// worker runs (DECISIONS.md #18). Each role is one service instance with the address other
// machines reach the worker at; the registry checks the role's readiness endpoint and routes
// traffic only to instances that pass.
package discovery

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

// ServicePrefix starts the registry name of every role, as in boogle-search.
const ServicePrefix = "boogle-"

// DefaultRefreshInterval is how often the announcer checks its instances are still registered,
// which restores them after the registry agent restarts or reaps them.
const DefaultRefreshInterval = 10 * time.Second

// ErrNoInstance means an announcer was built without anything to announce.
var ErrNoInstance = errors.New("discovery needs at least one instance")

// Instance is one role of one worker as the registry sees it.
type Instance struct {
	Role      string
	Node      string
	Host      string
	Port      int
	ReadyPath string
	Roles     string
}

// ServiceName is the registry name shared by every instance of the role.
func (instance Instance) ServiceName() string {
	return ServicePrefix + instance.Role
}

// ID is unique per role and node, so a restarted worker on the same node replaces its old entry.
func (instance Instance) ID() string {
	return instance.ServiceName() + "-" + instance.Node
}

// Registry is the service registry the announcer writes to.
type Registry interface {
	Register(ctx context.Context, instance Instance) error
	Registered(ctx context.Context, id string) (bool, error)
	Deregister(ctx context.Context, id string) error
}

// Announcer registers its instances, keeps them registered and removes them on Leave.
type Announcer struct {
	registry  Registry
	instances []Instance
	refresh   time.Duration
}

// NewAnnouncer returns an announcer for the given instances.
func NewAnnouncer(registry Registry, instances []Instance, refresh time.Duration) (Announcer, error) {
	if len(instances) == 0 {
		return Announcer{}, ErrNoInstance
	}
	if registry == nil || refresh <= 0 {
		return Announcer{}, errors.New("discovery needs a registry and a positive refresh interval")
	}
	return Announcer{registry: registry, instances: instances, refresh: refresh}, nil
}

// Run registers every missing instance now and on every refresh tick until ctx ends. Registry
// errors are logged and retried on the next tick, so a registry that starts late is caught up.
func (announcer Announcer) Run(ctx context.Context) {
	ticker := time.NewTicker(announcer.refresh)
	defer ticker.Stop()
	for {
		announcer.ensureAll(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (announcer Announcer) ensureAll(ctx context.Context) {
	for _, instance := range announcer.instances {
		if err := announcer.ensure(ctx, instance); err != nil && ctx.Err() == nil {
			slog.Warn("[DISCOVERY] registration failed, retrying", "service_id", instance.ID(), "error", err)
		}
	}
}

func (announcer Announcer) ensure(ctx context.Context, instance Instance) error {
	registered, err := announcer.registry.Registered(ctx, instance.ID())
	if err != nil || registered {
		return err
	}
	if err := announcer.registry.Register(ctx, instance); err != nil {
		return err
	}
	slog.Info("[DISCOVERY] registered", "service", instance.ServiceName(), "service_id", instance.ID(),
		"address", fmt.Sprintf("%s:%d", instance.Host, instance.Port), "check", instance.ReadyPath)
	return nil
}

// Leave deregisters every instance; it returns the joined errors of the ones that failed, which
// the registry then removes on its own once their checks stay critical.
func (announcer Announcer) Leave(ctx context.Context) error {
	failures := []error{}
	for _, instance := range announcer.instances {
		if err := announcer.registry.Deregister(ctx, instance.ID()); err != nil {
			failures = append(failures, fmt.Errorf("deregister %s: %w", instance.ID(), err))
			continue
		}
		slog.Info("[DISCOVERY] deregistered", "service_id", instance.ID())
	}
	return errors.Join(failures...)
}
