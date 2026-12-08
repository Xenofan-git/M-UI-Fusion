import http.cookiejar, json, os, re, secrets, socket, ssl, subprocess, sys
import urllib.error, urllib.request
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

ROOT = Path("/opt/m-ui-fusion-docker/data")
PORT = 45203
PROXY_PORTS = { "http": 45204, "socks5": 45205, "mixed": 45206 }
FIXTURE_PORT = 45207
PANEL_ORIGIN = f"https://127.0.0.1:{PORT}"
CERT = ROOT / "ci-panel.crt"
KEY = ROOT / "ci-panel.key"
CREDS = Path(sys.argv[2]) / "credentials.json"

def inspect_state():
    return json.loads((ROOT / "state.json").read_text())

def check(condition, name):
    if not condition:
        raise SystemExit("FAIL: " + name)

def request(opener, base, path, body=None, headers=None, timeout=7):
    if body is not None:
        body = json.dumps(body).encode()
    h = {"Origin": base, "Content-Type": "application/json"}
    h.update(headers or {})
    req = urllib.request.Request(base + path, data=body, headers=h)
    try:
        try:
            rsp = opener.open(req, timeout=timeout)
        except urllib.error.HTTPError as error:
            rsp = error
        with rsp:
            code = rsp.getcode()
            data = rsp.read(8 * 1024 * 1024)
    except (OSError, TimeoutError) as error:
        # Never print a URL, exception text, request JSON or secrets on CI.
        raise SystemExit("FAIL: transport did not complete (" + type(error).__name__ + ")") from None
    try:
        data = json.loads(data)
    except (ValueError, UnicodeDecodeError):
        pass
    return code, data

def panel_opener(tls):
    args = [urllib.request.ProxyHandler({}), urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar())]
    if tls:
        args.append(urllib.request.HTTPSHandler(context=ssl.create_default_context(cafile=str(CERT))))
    return urllib.request.build_opener(*args)

def panel_login(base, panel_path, username, password, tls, timeout=7):
    op = panel_opener(tls)
    code, body = request(op, base, panel_path + "login", timeout=timeout)
    check(code == 200 and isinstance(body, bytes) and b'login-form' in body, "real panel login page")
    code, _ = request(op, base, panel_path + "api/state", timeout=timeout)
    check(code == 401, "unauthenticated panel read denied")
    code, _ = request(op, base, panel_path + "api/auth/login", {"username": username, "password": password+"-wrong"}, timeout=timeout)
    check(code == 401, "wrong panel password denied")
    code, body = request(op, base, panel_path + "api/auth/login", {"username": username, "password": password}, timeout=timeout)
    check(code == 200 and body.get("success", body.get("ok", False)), "real panel login")
    code, body = request(op, base, panel_path + "api/state", timeout=timeout)
    check(code == 200 and body.get("data",{}).get("running") is True, "authorized Mihomo running via panel")
    return op, body["data"]

def core_version(state, timeout=7):
    address = state["settings"]["apiAddress"]
    secret = state["settings"]["apiSecret"]
    op = urllib.request.build_opener(urllib.request.ProxyHandler({}))
    status, _ = request(op, "http://" + address, "/version", timeout=timeout)
    check(status == 401, "Mihomo /version rejects unauthenticated requests")
    status, data = request(op, "http://" + address, "/version", headers={"Authorization":"Bearer " + secret}, timeout=timeout)
    check(status == 200 and bool(data.get("version")), "real authorized Mihomo /version")

def seed():
    state = inspect_state()
    settings = state["settings"]
    settings.update(panelListen=f"127.0.0.1:{PORT}", panelPath="/ci-persistent/", panelCertFile="/opt/m-ui/data/ci-panel.crt",
                    panelKeyFile="/opt/m-ui/data/ci-panel.key", uiTheme="md3", subscriptionPort=0)
    subprocess.run(["openssl", "req", "-x509", "-nodes", "-newkey", "rsa:2048", "-days", "1",
                    "-subj", "/CN=127.0.0.1", "-addext", "subjectAltName=IP:127.0.0.1",
                    "-out", str(CERT), "-keyout", str(KEY)], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, check=True)
    proxy_password = secrets.token_hex(18)
    state["inbounds"] = [{"id": f"ci-{kind}", "name": f"ci-{kind}", "type": "socks" if kind=="socks5" else kind,
                          "listen": "127.0.0.1", "port": port, "enabled": True, "username": "ci-proxy",
                          "password": proxy_password, "simpleAuthEnabled": True, "simpleAuthConfigured": True}
                         for kind,port in PROXY_PORTS.items()]
    state["mihomoBasics"] = {"watchdogEnabled": True, "mode": "rule", "directIpVersion": "dual"}
    state["smartHealth"] = {"enabled": True, "normalSeconds": 120, "degradedSeconds": 30, "offlineSeconds": 15, "services": ["vk"]}
    state["outbounds"] = [
        {"id":"ci-outbound", "name":"ci-outbound", "kind":"proxy", "type":"http",
         "server":"127.0.0.1", "port":FIXTURE_PORT},
        {"id":"ci-select", "name":"ci-select", "kind":"group", "type":"url-test", "proxies":["ci-outbound"],
         "testUrl":"http://ci-route.invalid/health", "timeout":1800, "interval":120}
    ]
    state["routingRules"] = [{"id":"ci-rule", "type":"DOMAIN", "payload":"ci-route.invalid", "target":"ci-select"},
                              {"id":"ci-block", "type":"DOMAIN", "payload":"ci-block.invalid", "target":"REJECT"},
                              {"id":"ci-default", "type":"MATCH", "target":"DIRECT"}]
    state["outboundSubscriptions"] = [{"id":"ci-sub","name":"ci fixture","url":"https://example.invalid/fixture",
                                        "enabled":False,"intervalMinutes":120,"filterKeep":"ci-only"}]
    cred = json.loads(CREDS.read_text())
    cred["proxy_password"] = proxy_password
    CREDS.write_text(json.dumps(cred))
    (ROOT / "state.json").write_text(json.dumps(state))

def capture_fresh(log):
    state = inspect_state()
    settings = state["settings"]
    pw = re.search(r"^\s*Password:\s*(\w[^\r\n]*)\s*$", Path(log).read_text(), re.MULTILINE | re.IGNORECASE)
    check(pw and pw.group(1).strip().lower() not in ("unchanged", "admin"), "fresh private generated credentials printed")
    CREDS.write_text(json.dumps({"username":settings["username"],"password":pw.group(1).strip()}))
    installed_port=int(settings["panelListen"].rsplit(":",1)[1])
    panel_login(f"http://127.0.0.1:{installed_port}",settings["panelPath"],settings["username"],pw.group(1).strip(),False,timeout=30)
    core_version(state,timeout=30)
    print("PASS: real initial panel authentication and Mihomo controller")

def proxy_call(kind, port, password=None, host="ci-route.invalid"):
    # Using stdin config keeps proxy credentials out of argv and runner logs.
    args = ["curl", "-fsS", "--max-time", "5", "--noproxy", "",
            "--proxy", f"{kind}://127.0.0.1:{port}", "--config", "-",
            f"http://{host}/canary"]
    cfg = '' if password is None else 'proxy-user = "ci-proxy:' + password + '"\n'
    return subprocess.run(args, input=cfg.encode(), capture_output=True, check=False)

def functional(wait_watchdog):
    c = json.loads(CREDS.read_text())
    op, s = panel_login(PANEL_ORIGIN,"/ci-persistent/",c["username"],c["password"],True)
    check(s.get("panelTLS",{}).get("valid") is True, "persistent TLS valid")
    check(s.get("state",{}).get("outboundSubscriptions",[])[0].get("filterKeep") == "ci-only", "persistent subscription and filter metadata")
    core_version(inspect_state())
    for proto, port in PROXY_PORTS.items():
        modes = ["http"] if proto=="http" else ["socks5h"] if proto=="socks5" else ["http","socks5h"]
        for mode in modes:
            out = proxy_call(mode,port,c["proxy_password"])
            check(out.returncode == 0 and b"mui-ci-flow-canary" in out.stdout, "real routed TCP via " + proto + "/" + mode)
            check(proxy_call(mode,port).returncode != 0, "unauthenticated proxy denied: " + proto + "/" + mode)
    check(proxy_call("http",PROXY_PORTS["http"],c["proxy_password"],host="ci-block.invalid").returncode != 0, "blocking rule enforced")
    if wait_watchdog:
        import time
        for _ in range(40):
            _, body = request(op,PANEL_ORIGIN,"/ci-persistent/api/state")
            dog = body.get("data",{}).get("mihomoWatchdog",{})
            _, health = request(op,PANEL_ORIGIN,"/ci-persistent/api/mihomo/smart-health")
            smart = health.get("data",{}).get("status",{})
            if dog.get("enabled") and dog.get("state")=="healthy" and smart.get("applied") and smart.get("mode")=="normal" and smart.get("healthy",0)>0:
                break
            time.sleep(1)
        else:
            raise SystemExit("FAIL: watchdog or Smart Health did not probe the running real core")
    if "--web-update" in sys.argv:
        check_web_update(op)
    if "--import-subscription" in sys.argv:
        import_subscription(op)
    print("PASS: TLS certificate and real authenticated HTTP/SOCKS5/Mixed roundtrips, rule, outbound and selector, unauthorized refusals, preserved subscription metadata")

def check_web_update(op):
    _, result = request(op, PANEL_ORIGIN, "/ci-persistent/api/panel/update", timeout=30)
    d = result.get("data",{})
    check(d.get("updateMode")=="docker" and d.get("canInstall") is False and
          d.get("canReplace") is False and d.get("dockerStatus") in ("unavailable","available","current","ahead"),
          "runtime Docker-specific update check")
    status, _ = request(op, PANEL_ORIGIN, "/ci-persistent/api/panel/update", {"tag":"v1.0.0"})
    check(status==409, "Docker rejects native updater from authorized panel session")

def import_subscription(op):
    sha = os.environ.get("MUI_TEST_SHA","")
    check(bool(re.fullmatch(r"[a-f0-9]{40}", sha)), "pinned public test subscription commit")
    url = f"https://raw.githubusercontent.com/Xenofan-git/M-UI-Fusion/{sha}/tests/docker-subscription-canary.yaml"
    endpoint = "/ci-persistent/api/mihomo/subscriptions"
    status, result = request(op,PANEL_ORIGIN,endpoint,
        {"name":"CI real HTTPS fixture","url":url,"enabled":False,"intervalMinutes":120,
         "group":"ci-https-balancer","filterKeep":"ci-keep","createGroup":True,"groupType":"select"},timeout=40)
    check(status==200 and result.get("ok"), "real HTTPS subscription download and balancer creation")
    _, result = request(op,PANEL_ORIGIN,endpoint)
    selected = next((x for x in result.get("data",[]) if x.get("name")=="CI real HTTPS fixture"),{})
    check(selected.get("nodeCount")==1 and len(selected.get("filteredNodes",[]))==1, "subscription selects one of two nodes")
    _, st = request(op,PANEL_ORIGIN,"/ci-persistent/api/state")
    matches = [i for i in st["data"]["state"]["outbounds"] if i.get("name")=="ci-https-balancer"]
    check(len(matches)==1 and len(matches[0].get("proxies",[]))==1, "balancer contains the allowed node only")

def serve():
    class Fixture(BaseHTTPRequestHandler):
        def log_message(self, *_):
            pass
        def do_CONNECT(self):
            if self.path != "ci-route.invalid:80":
                self.send_error(403)
                return
            self.send_response(200,"Connection established")
            self.end_headers()
            self.wfile.flush()
            self.connection.settimeout(4)
            self.handle_one_request()
        def do_HEAD(self):
            if self.path.endswith("/health"):
                self.send_response(204)
                self.end_headers()
                return
            self.send_error(404)
        def do_GET(self):
            if self.path.endswith("/health"):
                self.do_HEAD()
                return
            if not self.path.endswith("/canary"):
                self.send_error(404)
                return
            content = b"mui-ci-flow-canary\n"
            self.send_response(200)
            self.send_header("Content-Length",str(len(content)))
            self.end_headers()
            self.wfile.write(content)
    ThreadingHTTPServer(("127.0.0.1", FIXTURE_PORT), Fixture).serve_forever()

if __name__ == "__main__":
    task = sys.argv[1]
    if task == "serve": serve()
    if task == "fresh": capture_fresh(sys.argv[3])
    if task == "seed": seed()
    if task == "functional": functional("--watchdog" in sys.argv)
    if task == "snapshot":
        state = inspect_state()
        state = {k:state.get(k) for k in ("settings", "inbounds", "outbounds","routingRules","mihomoBasics","smartHealth","outboundSubscriptions")}
        for inbound in state.get("inbounds") or []: inbound.pop("traffic", None)
        print(json.dumps(state, sort_keys=True))
