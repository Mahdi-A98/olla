package balancer

import (
	"context"
	"fmt"
	"math/rand"
	"sort"

	"github.com/thushan/olla/internal/core/domain"
	"github.com/thushan/olla/internal/core/ports"
)

// PrioritySelector implements priority-based endpoint selection with connection tracking
type PrioritySelector struct {
	statsCollector ports.StatsCollector
}

// NewPrioritySelector creates a new priority-based endpoint selector
func NewPrioritySelector(statsCollector ports.StatsCollector) *PrioritySelector {
	return &PrioritySelector{
		statsCollector: statsCollector,
	}
}

// Name returns the name of the selection strategy
func (p *PrioritySelector) Name() string {
	return DefaultBalancerPriority
}

// Select chooses the highest priority routable endpoint with weighted selection for non-healthy statuses
func (p *PrioritySelector) Select(ctx context.Context, endpoints []*domain.Endpoint) (*domain.Endpoint, error) {
	if len(endpoints) == 0 {
		return nil, fmt.Errorf("no endpoints available")
	}

	// Filter only routable endpoints
	routable := make([]*domain.Endpoint, 0, len(endpoints))
	for _, endpoint := range endpoints {
		if endpoint.Status.IsRoutable() {
			routable = append(routable, endpoint)
		}
	}

	if len(routable) == 0 {
		return nil, fmt.Errorf("no routable endpoints available")
	}

	// Sort by priority (highest first)
	sort.Slice(routable, func(i, j int) bool {
		return routable[i].Priority > routable[j].Priority
	})

	// Get the highest priority tier
	highestPriority := routable[0].Priority
	// Pre-allocate with capacity for all routable endpoints (worst case all have same priority)
	highestPriorityEndpoints := make([]*domain.Endpoint, 0, len(routable))

	for _, endpoint := range routable {
		if endpoint.Priority == highestPriority {
			highestPriorityEndpoints = append(highestPriorityEndpoints, endpoint)
		} else {
			break // Since sorted, we can break early
		}
	}

	// If only one endpoint at highest priority, return it
	if len(highestPriorityEndpoints) == 1 {
		return highestPriorityEndpoints[0], nil
	}

	// Multiple endpoints at same priority - use weighted selection
	return p.weightedSelect(highestPriorityEndpoints), nil
}

// weightedSelect performs weighted selection based on endpoint status
func (p *PrioritySelector) weightedSelect(endpoints []*domain.Endpoint) *domain.Endpoint {
    if len(endpoints) == 1 {
        return endpoints[0]
    }

    // Step 1: normalize admin weights (static)
    staticWeights := NormalizeWeights(endpoints)

    // Step 2: build combined weights
    combinedWeights := make([]float64, len(endpoints))
    totalWeight := 0.0

    for i, ep := range endpoints {
        base := float64(staticWeights[i])
        status := ep.Status.GetTrafficWeight()

        combined := base * status

        // prevent zero → complete starvation, but still ALMOST zero
        if combined <= 0 {
            combined = 0.00001
        }

        combinedWeights[i] = combined
        totalWeight += combined
    }

    if totalWeight == 0 {
        // fallback: random
        return endpoints[rand.Intn(len(endpoints))]
    }

    // Step 3: weighted random selection
    r := rand.Float64() * totalWeight
    running := 0.0

    for i, ep := range endpoints {
        running += combinedWeights[i]
        if r <= running {
            return ep
        }
    }

    return endpoints[len(endpoints)-1]
}

// IncrementConnections increments the connection count for an endpoint
func (p *PrioritySelector) IncrementConnections(endpoint *domain.Endpoint) {
	p.statsCollector.RecordConnection(endpoint, 1)
}

// DecrementConnections decrements the connection count for an endpoint
func (p *PrioritySelector) DecrementConnections(endpoint *domain.Endpoint) {
	p.statsCollector.RecordConnection(endpoint, -1)
}
