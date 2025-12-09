package balancer

import (
    "github.com/thushan/olla/internal/core/domain"
)

func gcd(a, b int) int {
    for b != 0 {
        a, b = b, a%b
    }
    return a
}

func gcdList(nums []int) int {
    g := nums[0]
    for _, n := range nums[1:] {
        g = gcd(g, n)
    }
    return g
}

// Create a weighted list using ratios instead of raw weights
func ExpandByWeightRatio(endpoints []*domain.Endpoint) []*domain.Endpoint {
    if len(endpoints) == 0 {
        return nil
    }

    weights := make([]int, len(endpoints))
    for i, ep := range endpoints {
        w := ep.EffectiveWeight()
        weights[i] = w
    }

    g := gcdList(weights)

    expanded := make([]*domain.Endpoint, 0)
    for i, ep := range endpoints {
        normalized := weights[i] / g
        if normalized < 1 {
            normalized = 1
        }
        for j := 0; j < normalized; j++ {
            expanded = append(expanded, ep)
        }
    }

    return expanded
}


func NormalizeWeights(endpoints []*domain.Endpoint) []int {
    weights := make([]int, len(endpoints))

    for i, ep := range endpoints {
        w := ep.EffectiveWeight()
        weights[i] = w
    }

    g := gcdList(weights)
    if g <= 0 {
        return weights
    }

    for i := range weights {
        weights[i] /= g
        if weights[i] < 1 {
            weights[i] = 1
        }
    }

    return weights
}
