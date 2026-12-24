#!/bin/bash
# Must be called with a compiled internal/app Go test executable and Mihomo.
set -Eeuo pipefail
if [[ "${MUI_TPROXY_INSIDE:-}" != 1 ]]; then
 [[ $(id -u) == 0 ]] || { echo 'root required'; exit 1; }
 [[ $# == 2 || ( $# == 3 && "$3" == onearm ) ]] || { echo 'usage: tproxy-netns.sh GO_TEST_BINARY MIHOMO'; exit 2; }
 export MUI_TPROXY_INSIDE=1
 if [[ "${3:-}" == onearm ]]; then export MUI_TPROXY_ONEARM=1; fi
 exec unshare --net -- "$0" "$(realpath "$1")" "$(realpath "$2")"
fi
[[ "$(readlink /proc/self/ns/net)" != "$(readlink /proc/1/ns/net)" ]] || { echo 'Refusing host namespace'; exit 3; }
client= origin= server= proxy= proxy_dir=
cleanup(){ for p in "$proxy" "$server" "$client" "$origin"; do if [[ -n "$p" ]]; then kill "$p" 2>/dev/null || :; fi; done; wait 2>/dev/null || :; [[ -z "$proxy_dir" ]] || rm -rf "$proxy_dir"; }
trap cleanup EXIT
ip link set lo up
sysctl -qw net.ipv4.ip_forward=1
unshare --net sleep 120 & client=$!
unshare --net sleep 120 & origin=$!
for n in "$client" "$origin"; do
 for i in $(seq 1 50); do [[ "$(readlink /proc/"$n"/ns/net 2>/dev/null)" != "$(readlink /proc/self/ns/net)" ]] && break; sleep .1; done
 test -e /proc/"$n"/ns/net
done
if [[ "${MUI_TPROXY_ONEARM:-}" == 1 ]]; then
 # The modem namespace provides a virtual Ethernet switch with both clients
 # and gateway attached. There is only one LAN/WAN port on the gateway.
 ip link add lablan type veth peer name brgw
 ip link set brgw netns "$origin"
 ip link add brcl type veth peer name cl0
 ip link set brcl netns "$origin"; ip link set cl0 netns "$client"
 ip addr add 10.77.44.1/24 dev lablan; ip link set lablan up
 nsenter -t "$origin" -n ip link add br0 type bridge
 nsenter -t "$origin" -n ip link set brgw master br0
 nsenter -t "$origin" -n ip link set brcl master br0
 nsenter -t "$origin" -n ip link set brgw up
 nsenter -t "$origin" -n ip link set brcl up
 nsenter -t "$origin" -n ip link set br0 up
 nsenter -t "$origin" -n ip addr add 10.77.44.254/24 dev br0
 nsenter -t "$origin" -n ip addr add 198.18.44.2/32 dev lo
 ip route add default via 10.77.44.254 dev lablan
 sysctl -qw net.ipv4.conf.all.send_redirects=0 net.ipv4.conf.lablan.send_redirects=0
 # SOCKS fixture with TCP and UDP support, isolated on modem namespace.
 proxy_dir=$(mktemp -d)
 cat > "$proxy_dir/config.yaml" <<'YAML'
socks-port: 1080
mixed-port: 1081
allow-lan: true
bind-address: "10.77.44.254"
mode: direct
log-level: error
ipv6: false
YAML
 nsenter -t "$origin" -n "$2" -d "$proxy_dir" -f "$proxy_dir/config.yaml" >"$proxy_dir/core.log" 2>&1 & proxy=$!
 for i in $(seq 1 30); do nsenter -t "$origin" -n ss -lnt | grep -q ':1080 ' && break; sleep .2; done
 nsenter -t "$origin" -n ss -lnt | grep -q ':1080 '
else
 ip link add lablan type veth peer name cl0
 ip link add labwan type veth peer name wan0
 ip link set cl0 netns "$client"
 ip link set wan0 netns "$origin"
 ip addr add 10.77.44.1/24 dev lablan
 ip addr add 198.18.44.1/24 dev labwan
 ip link set lablan up; ip link set labwan up
 nsenter -t "$origin" -n ip link set wan0 up
 nsenter -t "$origin" -n ip addr add 198.18.44.2/24 dev wan0
 nsenter -t "$origin" -n ip route add default via 198.18.44.1
fi
nsenter -t "$client" -n ip link set lo up
nsenter -t "$client" -n ip link set cl0 address 02:00:00:00:44:01
nsenter -t "$client" -n ip link set cl0 up
nsenter -t "$client" -n ip addr add 10.77.44.2/24 dev cl0
nsenter -t "$client" -n ip route add default via 10.77.44.1
if [[ "${MUI_TPROXY_ONEARM:-}" == 1 ]]; then
 # Independent ingress with the same synthetic MAC, not part of TProxy.
 ip link add labother type veth peer name clother
 ip link set clother netns "$client"
 ip addr add 10.78.44.1/24 dev labother; ip link set labother up
 nsenter -t "$client" -n ip link set clother address 02:00:00:00:44:01
 nsenter -t "$client" -n ip addr add 10.78.44.2/24 dev clother
 nsenter -t "$client" -n ip link set clother up
 nsenter -t "$client" -n ip route add default via 10.78.44.1 dev clother table 78
 nsenter -t "$client" -n ip rule add from 10.78.44.2 table 78
 nsenter -t "$origin" -n ip route add 10.78.44.0/24 via 10.77.44.1
fi
nsenter -t "$origin" -n ip link set lo up
nft add table inet lab_neighbor
nsenter -t "$origin" -n python3 -u - <<'PY' &
import socket,threading,time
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
def http_conn(c):
 with c:
  c.settimeout(5)
  try:
   data=b""
   while b"\r\n\r\n" not in data:
    part=c.recv(4096)
    if not part:return
    data+=part
   if data.startswith(b"GET /health "):
    c.sendall(b"HTTP/1.1 204 No Content\r\nContent-Length: 0\r\nConnection: close\r\n\r\n");return
   c.sendall(b"HTTP/1.1 200 OK\r\nContent-Length: 2\r\nConnection: keep-alive\r\n\r\nOK")
   time.sleep(15)
  except OSError:pass
def http():
 s=socket.socket();s.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,1);s.bind(("198.18.44.2",80));s.listen()
 while True:
  c,_=s.accept();threading.Thread(target=http_conn,args=(c,),daemon=True).start()
threading.Thread(target=http,daemon=True).start()
threading.Thread(target=tcp,daemon=True).start()
udp()
PY
server=$!
sleep .3
MUI_TPROXY_INTEGRATION=1 MUI_TPROXY_CLIENT_PID="$client" MUI_TPROXY_ORIGIN_PID="$origin" MUI_TPROXY_MIHOMO="$2" "$1" -test.run '^TestTProxyIsolatedRealMihomo$' -test.v -test.timeout=90s
