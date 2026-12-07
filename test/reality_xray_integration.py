"""Smoke-test generated Qt config with Xray and disposable localhost fixtures.

Usage: python3 test/reality_xray_integration.py PATH_TO_XRAY PATH_TO_CONFIG_GENERATOR PATH_TO_COVER_SERVER [PATH_TO_NEKOBOX_CORE]
Requires curl and OpenSSL (for the temporary certificate).
"""
from contextlib import ExitStack
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import json
from pathlib import Path
import re
from queue import Queue
import socket
import socketserver
import subprocess as sp
import sys
import tempfile
from threading import Thread
import time

HOST = "127.0.0.1"
UUID = "8ed472da-45a5-4af9-826a-35a235c6061c"
SID = "01234567"


class Endpoint(BaseHTTPRequestHandler):
    def do_GET(self):
        self.send_response(204)
        self.end_headers()

    def log_message(self, *_):
        pass


def uint(data):
    return int.from_bytes(data, "big")


def client_hello_shares(hello):
    if hello[0] != 1:
        raise ValueError("expected ClientHello")
    pos = 38  # handshake header, legacy version, random
    pos += 1 + hello[pos]  # session id
    pos += 2 + uint(hello[pos:pos + 2])  # cipher suites
    pos += 1 + hello[pos]  # compression
    end = pos + 2 + uint(hello[pos:pos + 2])
    pos += 2
    while pos < end:
        kind, length = uint(hello[pos:pos + 2]), uint(hello[pos + 2:pos + 4])
        pos += 4
        if kind == 51:  # key_share
            entries = hello[pos + 2:pos + length]
            groups = set()
            while entries:
                groups.add(uint(entries[:2]))
                entries = entries[4 + uint(entries[2:4]):]
            return groups
        pos += length
    return set()


class Relay(socketserver.BaseRequestHandler):
    def handle(self):
        # Transparent equivalent of the existing sing-box direct mapping inbound.
        with socket.create_connection((HOST, self.server.next_port), 3) as remote:
            def copy(src, dst):
                try:
                    while data := src.recv(65536):
                        dst.sendall(data)
                except OSError:
                    pass
                finally:
                    try:
                        dst.shutdown(socket.SHUT_WR)
                    except OSError:
                        pass

            def read_exactly(size):
                data = bytearray()
                while len(data) < size:
                    part = self.request.recv(size - len(data))
                    if not part:
                        raise EOFError("incomplete TLS record")
                    data.extend(part)
                return data

            header = read_exactly(5)
            if header[0] != 22:
                return
            hello = read_exactly(uint(header[3:5]))
            self.server.shares.put(client_hello_shares(hello))
            remote.sendall(header + hello)
            outgoing = Thread(target=copy, args=(self.request, remote), daemon=True)
            outgoing.start()
            copy(remote, self.request)
            outgoing.join(timeout=2)


class RelayServer(socketserver.ThreadingTCPServer):
    daemon_threads = True


def start_listener(stack, listener):
    stack.enter_context(listener)
    Thread(target=listener.serve_forever, daemon=True).start()
    stack.callback(listener.shutdown)
    return listener.server_address[1]


def unused_port():
    with socket.socket() as sock:
        sock.bind((HOST, 0))
        return sock.getsockname()[1]


def launch(stack, args, cfg=None):
    child = stack.enter_context(sp.Popen(args, stdin=sp.PIPE if cfg is not None else sp.DEVNULL,
                                         stdout=sp.DEVNULL, stderr=sp.DEVNULL))
    def stop():
        if child.poll() is None:
            child.kill()
    stack.callback(stop)
    if cfg is not None:
        child.stdin.write(cfg)
        child.stdin.close()
    return child


def wait_local(process, port):
    for _ in range(100):
        if process.poll() is not None:
            raise RuntimeError(f"Child exited before listening on {port}")
        try:
            with socket.create_connection((HOST, port), 0.1):
                return
        except OSError:
            time.sleep(0.05)
    raise RuntimeError(f"Timed out waiting for {port}")


def request(port, endpoint):
    return sp.run(["curl", "--silent", "--show-error", "--output", "/dev/null",
                   "--write-out", "%{http_code}", "--max-time", "5", "--noproxy", "",
                   "--socks5-hostname", f"{HOST}:{port}", f"http://{HOST}:{endpoint}"],
                  capture_output=True, text=True)


def main(xray, generate, cover_server, nekobox_core=None):
    with ExitStack() as stack:
        tmp = Path(stack.enter_context(tempfile.TemporaryDirectory()))
        cert, key = tmp / "cover.crt", tmp / "cover.key"
        sp.run(["openssl", "req", "-x509", "-newkey", "rsa:2048", "-nodes", "-days", "1",
                "-subj", "/CN=cover.test", "-keyout", key, "-out", cert],
               check=True, capture_output=True)
        cover, inbound = [unused_port() for _ in range(2)]
        cover_process = launch(stack, [cover_server, f"{HOST}:{cover}", cert, key])
        wait_local(cover_process, cover)
        endpoint = start_listener(stack, ThreadingHTTPServer((HOST, 0), Endpoint))
        relay = RelayServer((HOST, 0), Relay)
        relay.next_port = inbound
        relay.shares = Queue()
        mapping = start_listener(stack, relay)
        keys = sp.check_output([xray, "x25519"], text=True)
        private = re.search(r"^PrivateKey:\s*(\S+)", keys, re.M)[1]
        public = re.search(r"^(?:Password \(PublicKey\)|Password|PublicKey):\s*(\S+)", keys, re.M)[1]
        server_cfg = {"inbounds": [{
            "listen": HOST, "port": inbound, "protocol": "vless",
            "settings": {"clients": [{"id": UUID, "flow": "xtls-rprx-vision"}], "decryption": "none"},
            "streamSettings": {"network": "raw", "security": "reality", "realitySettings": {
                "target": f"{HOST}:{cover}", "serverNames": ["cover.test"],
                "privateKey": private, "shortIds": [SID],
            }},
        }], "outbounds": [{"protocol": "freedom", "settings": {"finalRules": [
            {"action": "allow", "ip": ["127.0.0.1/32"], "port": str(endpoint), "network": "tcp"},
            {"action": "block", "delay": "0"},
        ]}}]}
        cmd = [xray, "run", "-format", "json", "-c", "stdin:"]
        server = launch(stack, cmd, json.dumps(server_cfg).encode())
        wait_local(server, inbound)

        for sid, success in [(SID, True), ("11234567", False)]:
            with ExitStack() as client_stack:
                socks = unused_port()
                cfg = sp.check_output([generate, str(mapping), str(socks), public, sid])
                sp.run([*cmd, "-test"], input=cfg, check=True, capture_output=True)
                client = launch(client_stack, cmd, cfg)
                wait_local(client, socks)
                result = request(socks, endpoint)
                if success:
                    assert result.returncode == 0 and result.stdout == "204", (result.stdout, result.stderr)
                    assert 4588 in relay.shares.get(timeout=1), "X25519MLKEM768 key share missing"
                else:
                    assert result.returncode != 0 and result.stdout != "204", result.stdout
        if nekobox_core:
            with ExitStack() as route_stack:
                socks, mapping_port, gui_port = [unused_port() for _ in range(3)]
                cfg = sp.check_output([generate, str(mapping_port), str(socks), public, SID])
                sidecar = launch(route_stack, cmd, cfg)
                wait_local(sidecar, socks)
                # Mirror the desktop's mixed ingress, sidecar SOCKS outbound, and direct mapping.
                config = {
                    "inbounds": [
                        {"type": "mixed", "tag": "mixed-in", "listen": HOST, "listen_port": gui_port},
                        {"type": "direct", "tag": "proxy-mapping", "listen": HOST, "listen_port": mapping_port,
                         "override_address": HOST, "override_port": mapping},
                    ],
                    "outbounds": [
                        {"type": "socks", "tag": "proxy", "server": HOST, "server_port": socks},
                        {"type": "direct", "tag": "direct"},
                    ],
                    "route": {"rules": [{"inbound": ["proxy-mapping"], "outbound": "direct"}], "final": "proxy"},
                }
                config_path = tmp / "nekobox.json"
                config_path.write_text(json.dumps(config))
                core = launch(route_stack, [nekobox_core, "run", "-c", str(config_path)])
                wait_local(core, gui_port)
                result = request(gui_port, endpoint)
                assert result.returncode == 0 and result.stdout == "204", (result.stdout, result.stderr)
            print("PASS: existing NekoBox ingress and direct mapping route through Xray and return HTTP 204.")
        print("PASS: ClientHello sends X25519MLKEM768 (4588); REALITY returns HTTP 204; wrong short ID is rejected.")


if __name__ == "__main__":
    main(*map(lambda x: str(Path(x).resolve()), sys.argv[1:]))
