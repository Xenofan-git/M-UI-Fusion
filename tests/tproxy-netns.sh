#!/bin/bash
# Must be called with a compiled internal/app Go test executable and Mihomo.
set -Eeuo pipefail
if [[ "${MUI_TPROXY_INSIDE:-}" != 1 ]]; then
 [[ $(id -u) == 0 ]] || { echo 'root required'; exit 1; }
 [[ $# == 2 ]] || { echo 'usage: tproxy-netns.sh GO_TEST_BINARY MIHOMO'; exit 2; }
 export MUI_TPROXY_INSIDE=1
 exec unshare --net -- "$0" "$(realpath "$1")" "$(realpath "$2")"
fi
[[ "$(readlink /proc/self/ns/net)" != "$(readlink /proc/1/ns/net)" ]] || { echo 'Refusing host namespace'; exit 3; }
client= origin= server=
cleanup(){ for p in "$server" "$client" "$origin"; do if [[ -n "$p" ]]; then kill "$p" 2>/dev/null || :; fi; done; wait 2>/dev/null || :; }
trap cleanup EXIT
ip link set lo up
sysctl -qw net.ipv4.ip_forward=1
unshare --net sleep 120 & client=$!
unshare --net sleep 120 & origin=$!
for n in "$client" "$origin"; do
 for i in $(seq 1 50); do [[ "$(readlink /proc/"$n"/ns/net 2>/dev/null)" != "$(readlink /proc/self/ns/net)" ]] && break; sleep .1; done
 test -e /proc/"$n"/ns/net
done
ip link add lablan type veth peer name cl0
ip link add labwan type veth peer name wan0
ip link set cl0 netns "$client"
ip link set wan0 netns "$origin"
ip addr add 10.77.44.1/24 dev lablan
ip addr add 198.18.44.1/24 dev labwan
ip link set lablan up; ip link set labwan up
nsenter -t "$client" -n ip link set lo up
nsenter -t "$client" -n ip link set cl0 up
nsenter -t "$client" -n ip addr add 10.77.44.2/24 dev cl0
nsenter -t "$client" -n ip route add default via 10.77.44.1
nsenter -t "$origin" -n ip link set lo up
nsenter -t "$origin" -n ip link set wan0 up
nsenter -t "$origin" -n ip addr add 198.18.44.2/24 dev wan0
nsenter -t "$origin" -n ip route add default via 198.18.44.1
nft add table inet lab_neighbor
nsenter -t "$origin" -n python3 -u - <<'PY' &
import socket,threading
def tcp():
 s=socket.socket();s.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,1)
 s.bind(("198.18.44.2",18080));s.listen()
 while True:
  c,_=s.accept()
  with c:
   c.settimeout(4)
   try:c.sendall(c.recv(1024))
   except OSError:pass
def udp():
 s=socket.socket(socket.AF_INET,socket.SOCK_DGRAM);s.bind(("198.18.44.2",18080))
 while True:
  data,src=s.recvfrom(65535);s.sendto(data,src)
threading.Thread(target=tcp,daemon=True).start()
udp()
PY
server=$!
sleep .3
MUI_TPROXY_INTEGRATION=1 MUI_TPROXY_CLIENT_PID="$client" MUI_TPROXY_MIHOMO="$2" "$1" -test.run '^TestTProxyIsolatedRealMihomo$' -test.v -test.timeout=90s
