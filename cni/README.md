# tossi-libs/cni — the SR-IOV pieces of the TossiCore DPDK user plane

Image `docker.io/adityagairola23/tossi-sriov-cni` (build: `docker build -f cni/Dockerfile -t <tag> cni`), used by the
UPF chart when the user plane runs DPDK over SR-IOV VFs.

| Folder | Program | Version kept |
|---|---|---|
| `sriov-cni/` | `sriov`: attaches a VF to the UPF pod | 2.10.0 |
| `sriov-network-device-plugin/` | `sriovdp`: tells Kubernetes which VFs a server has | 3.11.0 |
| `plugins/` (`ipam/dhcp`, `ipam/static`, `pkg/`) | `dhcp`, `static`: IP addresses for the attached ports | 1.9.1 |
| `vfioveth` | the VF-to-veth helper the UPF chart calls | — |

Each Go folder is its own module (its own `go.mod`), so the network functions that import tossi-libs never pull the
dependencies of these plugins. `jq` (a C program) is the official static 1.8.2 release, checksum-pinned in the
Dockerfile. Licences and copyright headers of the original projects are kept in each folder.
