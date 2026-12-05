#!/usr/bin/env python3
"""Installer contract tests: actual HTTP/TLS sockets, mocked service control."""
import http.server, pathlib, ssl, subprocess, tempfile, threading, unittest
SOURCE=pathlib.Path("install.sh").read_text()
def extract(start,end):
    a=SOURCE.index(start);return SOURCE[a:SOURCE.index(end,a+len(start))]
READINESS=extract("install_service() {","\n# Only manage the canonical installation")
LIFECYCLE=extract("select_install_action() {","\nstop_checked() {")
LOGIN=b'<html><form id="login-form"><input id="username"><input id="password"></form></html>'
class Handler(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        self.send_response(self.server.code if self.path=="/panel/login" else 404)
        if self.server.code==302:self.send_header("Location","/panel/login")
        self.send_header("Content-Length",str(len(self.server.body)))
        self.end_headers();self.wfile.write(self.server.body)
    def log_message(self,*args):pass

class Installer(unittest.TestCase):
    def setUp(self):
        self.tmp=tempfile.TemporaryDirectory();self.addCleanup(self.tmp.cleanup)
        self.server=http.server.HTTPServer(("127.0.0.1",0),Handler)
        self.server.code=200;self.server.body=LOGIN
        self.addCleanup(self.server.server_close)
    def start(self,tls=False):
        if tls:
            cert=pathlib.Path(self.tmp.name)/"cert.pem";key=pathlib.Path(self.tmp.name)/"key.pem"
            subprocess.run(["openssl","req","-x509","-newkey","rsa:2048","-nodes","-days","1","-subj","/CN=localhost","-keyout",str(key),"-out",str(cert)],check=True,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
            ctx=ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER);ctx.load_cert_chain(cert,key)
            self.server.socket=ctx.wrap_socket(self.server.socket,server_side=True)
        thread=threading.Thread(target=self.server.serve_forever,daemon=True);thread.start()
        self.addCleanup(self.server.shutdown)
    def run_probe(self,host="0.0.0.0",path="/panel/",tls="disabled",active=True,port=None):
        script="set -Eeuo pipefail\n"+READINESS+"\n"
        script+="panel_service_active(){ "+("return 0" if active else "return 1")+"; }\nsleep(){ :; }\n"
        script+='TEMP_DIR="$1"; shift; verify_panel_ready "$@"\n'
        r=subprocess.run(["bash","-c",script,"test",self.tmp.name,host,str(port or self.server.server_port),path,tls],capture_output=True,timeout=40)
        return r.returncode
    def test_http_wildcard(self):
        self.start();self.assertEqual(self.run_probe(),0)
    def test_http_explicit(self):
        self.start();self.assertEqual(self.run_probe(host="127.0.0.1"),0)
    def test_https_selfsigned(self):
        self.start(tls=True);self.assertEqual(self.run_probe(tls="enabled"),0)
    def test_wrong_html(self):
        self.server.body=b"unrelated web server";self.start();self.assertNotEqual(self.run_probe(),0)
    def test_redirect_is_not_success(self):
        self.server.code=302;self.start();self.assertNotEqual(self.run_probe(),0)
    def test_server_error(self):
        self.server.code=500;self.start();self.assertNotEqual(self.run_probe(),0)
    def test_inactive_service(self):
        self.start();self.assertNotEqual(self.run_probe(active=False),0)
    def test_wrong_path(self):
        self.start();self.assertNotEqual(self.run_probe(path="/other/"),0)
    def test_invalid_port(self):
        self.assertNotEqual(self.run_probe(port=65536),0)
    def test_explicit_service_failure(self):
        # Bash suppresses errexit in conditionals: a failed daemon-reload must
        # not be followed by enable or restart, and must not report success.
        p=pathlib.Path(self.tmp.name)
        (p/"m-ui.service").write_text("fixture")
        script="set -Eeuo pipefail\n"+READINESS+'\nTEMP_DIR="$1"; SYSTEMD_UNIT="$1/target"; INIT_SYSTEM=systemd\n'
        script+='systemctl(){ echo "$*" >&2; return 42; }; if install_service; then exit 99; else exit 0; fi'
        r=subprocess.run(["bash","-c",script,"test",str(p)],capture_output=True,text=True,timeout=10)
        self.assertEqual(r.returncode,0,r.stderr);self.assertIn("daemon-reload",r.stderr);self.assertNotIn("restart",r.stderr)
    def test_existing_noninteractive_requires_action(self):
        p=pathlib.Path(self.tmp.name);(p/"state").mkdir()
        script="set -Eeuo pipefail\n"+LIFECYCLE+'\nACTION=""; SSL_MENU=0; NO_BACKUP=0; UPDATE_ONLY=0; INSTALL_DIR="$1"; DATA_DIR="$1/state"; BIN_PATH="$1/bin"; CORE_PATH="$1/core"; SYSTEMD_UNIT="$1/unit"; OPENRC_UNIT="$1/openrc"; MANAGER_PATH="$1/link"; die(){ exit 77; }; select_install_action'
        r=subprocess.run(["bash","-c",script,"test",str(p)],capture_output=True,stdin=subprocess.DEVNULL,timeout=10)
        self.assertEqual(r.returncode,77)
    def test_os_release_does_not_change_requested_tag(self):
        fn=extract("source_os_release() {","\nmissing_dependencies() {")
        r=subprocess.run(["bash","-c","set -Eeuo pipefail\n"+fn+'\nVERSION=v1.0.0; source_os_release; [[ "$VERSION" == v1.0.0 && -n "$ID" ]]'],capture_output=True,timeout=5)
        self.assertEqual(r.returncode,0,r.stderr)
    def test_cancel_before_dependencies(self):
        r=subprocess.run(["bash","install.sh","--cancel"],capture_output=True,timeout=5)
        self.assertEqual(r.returncode,0)
if __name__=="__main__":unittest.main(verbosity=2)
