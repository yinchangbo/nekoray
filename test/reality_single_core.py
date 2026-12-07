"""Smoke-test the desktop gRPC path against a disposable local Xray test server.

Usage: python3 test/reality_xray_integration.py PATH_TO_XRAY_SERVER PATH_TO_NEKOBOX_CORE PATH_TO_COVER_SERVER
Requires curl, OpenSSL and Python gRPC stubs from the repository proto.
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
        # Transparent relay that records the TLS client key_share groups.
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


def main(xray, core, cover_server):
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

        import grpc
        import libcore_pb2 as pb
        import libcore_pb2_grpc as rpc
        rpc_port = unused_port()
        token = "local-ci-fixture-not-a-user-token"
        # Start only the project's single core; Xray above is the test server.
        client = launch(stack, [core, "nekobox", "-port", str(rpc_port), "-token", token])
        wait_local(client, rpc_port)
        with grpc.insecure_channel(f"{HOST}:{rpc_port}") as channel:
            api = rpc.LibcoreServiceStub(channel)
            md = (("nekoray_auth", token),)
            failed = api.Start(pb.LoadConfigReq(core_config='{"outbounds":[{"type":"not-a-real-protocol"}]}'),
                               metadata=md, timeout=8)
            assert failed.error
            for sid, success in [(SID, True), ("11234567", False)]:
                socks = unused_port()
                cfg = {
                    "_nekoray_generated": True,
                    "inbounds": [{"type": "mixed", "tag": "mixed-in", "listen": HOST, "listen_port": socks, "sniff": True}],
                    "outbounds": [
                        {"type": "vless", "tag": "proxy", "server": HOST, "server_port": mapping,
                         "uuid": UUID, "flow": "xtls-rprx-vision", "domain_strategy": "AsIs",
                         "tls": {"enabled": True, "server_name": "cover.test",
                                 "utls": {"enabled": True, "fingerprint": "chrome"},
                                 "reality": {"enabled": True, "public_key": public, "short_id": sid}}},
                        {"type": "block", "tag": "block"},
                    ],
                    "route": {"final": "proxy", "rules": [{"domain_suffix": [".invalid"], "outbound": "block"}]},
                }
                started = api.Start(pb.LoadConfigReq(core_config=json.dumps(cfg), stats_outbounds=["proxy"]),
                                    metadata=md, timeout=10)
                assert not started.error, started.error
                result = request(socks, endpoint)
                if success:
                    assert result.returncode == 0 and result.stdout == "204", (result.stdout, result.stderr)
                    assert 4588 in relay.shares.get(timeout=1), "X25519MLKEM768 was not sent"
                    stats = api.QueryStats(pb.QueryStatsReq(tag="proxy", direct="downlink"), metadata=md, timeout=8)
                    assert stats.traffic > 0, "the GUI traffic counter did not record bytes"
                else:
                    assert result.returncode != 0 and result.stdout != "204", result.stdout
                stopped = api.Stop(pb.EmptyReq(), metadata=md, timeout=10)
                assert not stopped.error, stopped.error
        print("PASS: GUI gRPC -> one sing-box core -> X25519MLKEM768 REALITY -> HTTP 204; bad short ID rejected.")


if __name__ == "__main__":
    main(*map(lambda x: str(Path(x).resolve()), sys.argv[1:]))
