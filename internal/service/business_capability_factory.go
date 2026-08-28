package service

import "petunia/internal/model"

type CapabilityStrategy interface {
	Capability() string
	Configure(map[string]string) map[string]string
}

type capabilityStrategy struct {
	capability string
}

func (s capabilityStrategy) Capability() string { return s.capability }
func (s capabilityStrategy) Configure(config map[string]string) map[string]string {
	copyConfig := make(map[string]string, len(config)+1)
	for key, value := range config {
		copyConfig[key] = value
	}
	copyConfig["capability"] = s.capability
	return copyConfig
}

type BusinessCapabilityFactory struct {
	strategies map[string]CapabilityStrategy
}

func NewBusinessCapabilityFactory() *BusinessCapabilityFactory {
	factory := &BusinessCapabilityFactory{strategies: make(map[string]CapabilityStrategy)}
	for _, capability := range model.AllCapabilities {
		factory.strategies[capability] = capabilityStrategy{capability: capability}
	}
	return factory
}

func (f *BusinessCapabilityFactory) Resolve(capabilities []string) map[string]CapabilityStrategy {
	resolved := make(map[string]CapabilityStrategy)
	for _, capability := range capabilities {
		if strategy, ok := f.strategies[capability]; ok {
			resolved[capability] = strategy
		}
	}
	return resolved
}

func (f *BusinessCapabilityFactory) ResolveForCategories(categoryIDs []string) map[string]CapabilityStrategy {
	return f.Resolve(categoryIDs)
}
