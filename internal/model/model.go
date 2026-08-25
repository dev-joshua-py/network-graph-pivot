// Package model defines the domain records ingested by ngp plus the
// normalized Dataset that drives graph construction and persistence.
package model

import (
	"fmt"
	"strings"
)

// Conventional host roles. Roles remain free-form strings; these constants
// exist so producers and consumers agree on common values.
const (
	RoleWorkstation      = "workstation"
	RoleServer           = "server"
	RoleDomainController = "domain-controller"
	RoleFirewall         = "firewall"
	RoleGateway          = "gateway"
)

// HostRecord describes one machine observed on the network.
type HostRecord struct {
	ID       string `json:"id"`
	IP       string `json:"ip,omitempty"`
	OS       string `json:"os,omitempty"`
	Role     string `json:"role,omitempty"`
	Zone     string `json:"zone,omitempty"`
	Critical bool   `json:"critical,omitempty"`
}

// PortRecord is an open network port on a host.
type PortRecord struct {
	Host    string `json:"host"`
	Port    int    `json:"port"`
	Proto   string `json:"proto,omitempty"` // tcp | udp (default tcp)
	Service string `json:"service,omitempty"`
	State   string `json:"state,omitempty"` // default open
	Banner  string `json:"banner,omitempty"`
}

// SessionRecord ties a user account to a host it is logged on to.
type SessionRecord struct {
	User string `json:"user"`
	Host string `json:"host"`
	Type string `json:"type,omitempty"` // local | rdp | ssh | winrm | console ...
}

// LinkRecord is an explicit directed connectivity edge between two hosts.
type LinkRecord struct {
	Src  string  `json:"src"`
	Dst  string  `json:"dst"`
	Kind string  `json:"kind,omitempty"` // route | trust | tunnel | winrm ...
	Cost float64 `json:"cost,omitempty"` // omitted or 0 => 1.0
}

// Dataset is the result of ingesting one or more sources. Row order is
// preserved so persisted snapshots round-trip deterministically.
type Dataset struct {
	Hosts    []HostRecord    `json:"hosts,omitempty"`
	Ports    []PortRecord    `json:"ports,omitempty"`
	Sessions []SessionRecord `json:"sessions,omitempty"`
	Links    []LinkRecord    `json:"links,omitempty"`

	// Warnings record non-fatal issues; invalid rows are dropped rather
	// than aborting ingestion so partially good intel stays usable.
	Warnings []string `json:"warnings,omitempty"`
}

// BuildOptions tunes how a Dataset becomes a graph.
type BuildOptions struct {
	// DeriveCredentials adds host<->host "credential" edges between every
	// pair of hosts sharing a logged-on user account.
	DeriveCredentials bool `json:"derive_credentials"`

	// SessionCost is the weight assigned to derived credential edges.
	// Must be greater than zero.
	SessionCost float64 `json:"session_cost"`
}

// DefaultBuildOptions returns the recommended construction options.
func DefaultBuildOptions() BuildOptions {
	return BuildOptions{DeriveCredentials: true, SessionCost: 1.25}
}

// Warnf appends a formatted warning to the dataset.
func (d *Dataset) Warnf(format string, args ...any) {
	d.Warnings = append(d.Warnings, fmt.Sprintf(format, args...))
}

// Merge folds another dataset into d, concatenating rows and warnings.
func (d *Dataset) Merge(o *Dataset) {
	if o == nil {
		return
	}
	d.Hosts = append(d.Hosts, o.Hosts...)
	d.Ports = append(d.Ports, o.Ports...)
	d.Sessions = append(d.Sessions, o.Sessions...)
	d.Links = append(d.Links, o.Links...)
	d.Warnings = append(d.Warnings, o.Warnings...)
}

// Normalize validates rows, fills defaults and drops garbage rows with a
// warning. It is idempotent: normalizing twice equals normalizing once,
// which keeps persisted-snapshot round trips lossless.
func (d *Dataset) Normalize() {
	hosts := make([]HostRecord, 0, len(d.Hosts))
	for _, h := range d.Hosts {
		h.ID = strings.TrimSpace(h.ID)
		if h.ID == "" {
			d.Warnf("host row dropped: missing id")
			continue
		}
		h.IP = strings.TrimSpace(h.IP)
		h.OS = strings.TrimSpace(h.OS)
		h.Role = strings.TrimSpace(h.Role)
		h.Zone = strings.TrimSpace(h.Zone)
		hosts = append(hosts, h)
	}
	d.Hosts = hosts

	ports := make([]PortRecord, 0, len(d.Ports))
	for _, p := range d.Ports {
		p.Host = strings.TrimSpace(p.Host)
		p.Proto = strings.ToLower(strings.TrimSpace(p.Proto))
		p.Service = strings.TrimSpace(p.Service)
		p.State = strings.ToLower(strings.TrimSpace(p.State))
		p.Banner = strings.TrimSpace(p.Banner)
		switch {
		case p.Host == "":
			d.Warnf("port row dropped: missing host")
		case p.Port < 1 || p.Port > 65535:
			d.Warnf("port row dropped: host %q has invalid port %d", p.Host, p.Port)
		default:
			if p.Proto == "" {
				p.Proto = "tcp"
			}
			if p.State == "" {
				p.State = "open"
			}
			ports = append(ports, p)
		}
	}
	d.Ports = ports

	sessions := make([]SessionRecord, 0, len(d.Sessions))
	for _, s := range d.Sessions {
		s.User = strings.TrimSpace(s.User)
		s.Host = strings.TrimSpace(s.Host)
		s.Type = strings.ToLower(strings.TrimSpace(s.Type))
		switch {
		case s.User == "":
			d.Warnf("session row dropped: missing user")
		case s.Host == "":
			d.Warnf("session row dropped: missing host")
		default:
			if s.Type == "" {
				s.Type = "local"
			}
			sessions = append(sessions, s)
		}
	}
	d.Sessions = sessions

	links := make([]LinkRecord, 0, len(d.Links))
	for _, l := range d.Links {
		l.Src = strings.TrimSpace(l.Src)
		l.Dst = strings.TrimSpace(l.Dst)
		l.Kind = strings.ToLower(strings.TrimSpace(l.Kind))
		switch {
		case l.Src == "" || l.Dst == "":
			d.Warnf("link row dropped: src and dst are required")
		case l.Cost < 0:
			d.Warnf("link %s->%s dropped: negative cost %g", l.Src, l.Dst, l.Cost)
		default:
			if l.Cost == 0 {
				l.Cost = 1
			}
			links = append(links, l)
		}
	}
	d.Links = links
}
