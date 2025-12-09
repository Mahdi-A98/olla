package balancer

import (
	"context"
	"fmt"
	"strconv"
	"sync/atomic"

	"github.com/thushan/olla/internal/core/domain"
	"github.com/thushan/olla/internal/core/ports"
)

type RoundRobinSelector struct {
	statsCollector ports.StatsCollector
	counter        uint64
}

func NewRoundRobinSelector(statsCollector ports.StatsCollector) *RoundRobinSelector {
	return &RoundRobinSelector{
		statsCollector: statsCollector,
	}
}

func (r *RoundRobinSelector) Name() string {
	return DefaultBalancerRoundRobin
}

// Select chooses endpoints in a round-robin fashion, filtering out non-routable endpoints
func (r *RoundRobinSelector) Select(ctx context.Context, endpoints []*domain.Endpoint) (*domain.Endpoint, error) {
    if len(endpoints) == 0 {
        return nil, fmt.Errorf("no endpoints available")
    }

    // Filter routable endpoints
    routable := make([]*domain.Endpoint, 0, len(endpoints))
    for _, ep := range endpoints {
        if ep.Status.IsRoutable() {
            routable = append(routable, ep)
        }
    }

    if len(routable) == 0 {
        return nil, fmt.Errorf("no routable endpoints available")
    }

    // Compute total weight
    total := 0
    weights := make([]int, len(routable))
    for i, ep := range routable {
        w := ep.EffectiveWeight()
        if w < 1 {
            w = 1
        }
        weights[i] = w
        total += w
    }

    // Round-robin counter mapped into [0, totalWeight)
    idx := (atomic.AddUint64(&r.counter, 1) - 1) % uint64(total)
    target := int(idx)

    // Select endpoint based on cumulative weights
    cumulative := 0
    for i, w := range weights {
        fmt.Println("ur: " + routable[i].URLString + " weight: " + strconv.Itoa(w))
        cumulative += w
        if target < cumulative {
            return routable[i], nil
        }
    }

    // Should never happen
    return routable[len(routable)-1], nil
}


func (r *RoundRobinSelector) IncrementConnections(endpoint *domain.Endpoint) {
	r.statsCollector.RecordConnection(endpoint, 1)
}

func (r *RoundRobinSelector) DecrementConnections(endpoint *domain.Endpoint) {
	r.statsCollector.RecordConnection(endpoint, -1)
}
