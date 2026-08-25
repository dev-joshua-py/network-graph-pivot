package main

// demoTopologyJSON is embedded so `ngp demo` works anywhere without
// shipping extra files. It models a small corporate estate: an edge zone
// (vpn + firewall), a DMZ, a management jump host, a core zone containing
// a domain controller, file server and SQL host, two workstations and one
// deliberately unreachable OT node.
const demoTopologyJSON = `{
  "hosts": [
    {"id": "vpn-gw", "ip": "10.0.0.1", "os": "Linux 6.8", "role": "gateway", "zone": "edge"},
    {"id": "fw-core", "ip": "10.0.0.2", "os": "PAN-OS 11", "role": "firewall", "zone": "edge"},
    {"id": "dmz-web01", "ip": "10.0.1.10", "os": "Ubuntu 22.04", "role": "server", "zone": "dmz"},
    {"id": "dmz-mail01", "ip": "10.0.1.20", "os": "Ubuntu 22.04", "role": "server", "zone": "dmz"},
    {"id": "jump-01", "ip": "10.0.2.5", "os": "Windows Server 2022", "role": "server", "zone": "mgmt"},
    {"id": "dc-01", "ip": "10.0.3.10", "os": "Windows Server 2022", "role": "domain-controller", "zone": "core", "critical": true},
    {"id": "fs-01", "ip": "10.0.3.20", "os": "Windows Server 2019", "role": "server", "zone": "core"},
    {"id": "sql-01", "ip": "10.0.3.30", "os": "Windows Server 2022", "role": "server", "zone": "core", "critical": true},
    {"id": "ws-alice", "ip": "10.0.4.11", "os": "Windows 11", "role": "workstation", "zone": "corp"},
    {"id": "ws-bob", "ip": "10.0.4.12", "os": "Windows 11", "role": "workstation", "zone": "corp"},
    {"id": "ot-historian", "ip": "10.9.9.5", "os": "VxWorks", "role": "server", "zone": "ot"}
  ],
  "ports": [
    {"host": "vpn-gw", "port": 443, "proto": "tcp", "service": "https"},
    {"host": "vpn-gw", "port": 1194, "proto": "udp", "service": "openvpn"},
    {"host": "dmz-web01", "port": 80, "proto": "tcp", "service": "http"},
    {"host": "dmz-web01", "port": 443, "proto": "tcp", "service": "https"},
    {"host": "dmz-web01", "port": 22, "proto": "tcp", "service": "ssh"},
    {"host": "dmz-mail01", "port": 25, "proto": "tcp", "service": "smtp"},
    {"host": "dmz-mail01", "port": 993, "proto": "tcp", "service": "imaps"},
    {"host": "jump-01", "port": 22, "proto": "tcp", "service": "ssh"},
    {"host": "jump-01", "port": 3389, "proto": "tcp", "service": "rdp"},
    {"host": "dc-01", "port": 88, "proto": "tcp", "service": "kerberos"},
    {"host": "dc-01", "port": 389, "proto": "tcp", "service": "ldap"},
    {"host": "dc-01", "port": 445, "proto": "tcp", "service": "smb"},
    {"host": "dc-01", "port": 5985, "proto": "tcp", "service": "winrm"},
    {"host": "fs-01", "port": 445, "proto": "tcp", "service": "smb"},
    {"host": "sql-01", "port": 1433, "proto": "tcp", "service": "mssql"},
    {"host": "ot-historian", "port": 502, "proto": "tcp", "service": "modbus"}
  ],
  "sessions": [
    {"user": "alice", "host": "ws-alice", "type": "console"},
    {"user": "alice", "host": "jump-01", "type": "ssh"},
    {"user": "bob", "host": "ws-bob", "type": "console"},
    {"user": "bob", "host": "fs-01", "type": "smb"},
    {"user": "svc-backup", "host": "dc-01", "type": "winrm"},
    {"user": "svc-backup", "host": "fs-01", "type": "local"},
    {"user": "svc-backup", "host": "sql-01", "type": "local"},
    {"user": "administrator", "host": "dc-01", "type": "console"}
  ],
  "links": [
    {"src": "vpn-gw", "dst": "dmz-web01", "kind": "route"},
    {"src": "vpn-gw", "dst": "dmz-mail01", "kind": "route"},
    {"src": "dmz-web01", "dst": "jump-01", "kind": "route"},
    {"src": "jump-01", "dst": "dc-01", "kind": "winrm", "cost": 1.5},
    {"src": "dc-01", "dst": "fs-01", "kind": "route"},
    {"src": "dc-01", "dst": "sql-01", "kind": "route"},
    {"src": "fw-core", "dst": "dc-01", "kind": "trust", "cost": 2},
    {"src": "fw-core", "dst": "vpn-gw", "kind": "route"}
  ]
}
`
