package handlers

import (
    "time"

    "github.com/thushan/olla/internal/config"
)

type DynamicProxyConfigAdapter struct {
    cfg *config.Config
}

func NewDynamicProxyConfigAdapter(cfg *config.Config) *DynamicProxyConfigAdapter {
    return &DynamicProxyConfigAdapter{cfg: cfg}
}

// Olla config has no prefix → return empty
func (p *DynamicProxyConfigAdapter) GetProxyPrefix() string {
    return ""
}

func (p *DynamicProxyConfigAdapter) GetConnectionTimeout() time.Duration {
    return p.cfg.Proxy.ConnectionTimeout
}

// Olla config does not have keepalive → return 0
func (p *DynamicProxyConfigAdapter) GetConnectionKeepAlive() time.Duration {
    return 0
}

func (p *DynamicProxyConfigAdapter) GetResponseTimeout() time.Duration {
    return p.cfg.Proxy.ResponseTimeout
}

func (p *DynamicProxyConfigAdapter) GetReadTimeout() time.Duration {
    return p.cfg.Proxy.ReadTimeout
}

func (p *DynamicProxyConfigAdapter) GetStreamBufferSize() int {
    return p.cfg.Proxy.StreamBufferSize
}

func (p *DynamicProxyConfigAdapter) GetProxyProfile() string {
    return p.cfg.Proxy.Profile
}
