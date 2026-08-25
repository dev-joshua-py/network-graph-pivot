# About ngp (network-graph-pivot)

**ngp** is an offline topology-analysis tool. You feed it structured records
about machines — hosts, open ports, logged-on users, and known network links
— and it builds a directed weighted graph, then answers questions like:

> "Starting from this workstation, what is the cheapest chain of hops by
> which an operator could reach the domain controller?"

That class of question is called **attack-path analysis**, and it is a core
activity of *defensive* security engineering: defenders must know which
credential reuse or firewall rules quietly connect low-value machines to
crown-jewel systems *before* someone hostile finds out for them.

## What it IS

* A **passive calculator**. It reads data files you provide (JSON/CSV) and
  computes shortest paths over them. Nothing more.
* Fully **offline**: it opens no sockets, scans nothing, probes nothing.
* Useful for blue teams, students, CTF authors, lab documentation, and
  anyone who wants BloodHound-style "path thinking" on small custom datasets.

## What it is NOT

* Not a scanner — it never touches the network.
* Not an exploit framework — it contains zero offensive capability.
* Not a replacement for enterprise AD-audit tooling — datasets are whatever
  you feed it.

## Example

The bundled demo (`ngp demo`) models a fictional corporate estate. Asking
`ngp path ws-alice sql-01 demo.json` yields:

```
path ws-alice -> sql-01 | cost 3.75 | 3 hop(s)
   1. ws-alice --[credential: alice] 1.25 --> jump-01
   2. jump-01 --[winrm] 1.50 --> dc-01
   3. dc-01 --[route] 1.00 --> sql-01
```

Translation for a defender: *Alice's account is shared onto a DMZ-adjacent
jump host; from there WinRM reaches the DC; the DC routes straight into the
SQL server.* Fix ideas follow immediately (remove the session, close the
WinRM link, segment the route).

## Legal / responsible use

Use only with data you are authorized to process (your own labs, your
employer's environment, public teaching material). The authors accept no
liability for misuse. See the MIT `LICENSE`.