package container

import (
	"fmt"
	"go-onion-boilerplate/config"
)

type Container struct {
	Infra    *InfraContainer
	Services *ServiceContainer
	Usecase  *UsecaseContainer
	HTTP     *HTTPContainer
}

func New(cfg *config.Config) (*Container, error) {
	// Layer 1: Infrastructure
	infra, err := newInfraContainer(cfg)
	if err != nil {
		return nil, fmt.Errorf("infra init: %w", err)
	}

	// Layer 2: Services
	services := newServiceContainer(infra)

	// Layer 3: Usecase
	usecase := newUsecaseContainer(infra, services)

	// Layer 4: HTTP
	http := newHTTPContainer(infra, services, usecase)

	return &Container{
		Infra:    infra,
		Services: services,
		Usecase:  usecase,
		HTTP:     http,
	}, nil
}
