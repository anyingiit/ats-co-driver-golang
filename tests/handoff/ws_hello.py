#!/usr/bin/env python3
"""Minimal RFC6455 client: connect to dashboard /ws, verify hello frame."""
import base64, json, os, socket, struct, sys, time

def main():
    url = sys.argv[1]
    hostport = url.split("://", 1)[1].split("/", 1)[0]
    host, port = hostport.rsplit(":", 1)
    key = base64.b64encode(os.urandom(16)).decode()
    req = ("GET /ws HTTP/1.1\r\nHost: " + hostport + "\r\n"
           "Upgrade: websocket\r\nConnection: Upgrade\r\n"
           "Sec-WebSocket-Key: " + key + "\r\nSec-WebSocket-Version: 13\r\n\r\n")
    s = socket.create_connection((host, int(port)), timeout=5)
    s.sendall(req.encode())
    buf = b""
    while b"\r\n\r\n" not in buf:
        chunk = s.recv(4096)
        if not chunk:
            print("no handshake response", file=sys.stderr); return 1
        buf += chunk
    head, rest = buf.split(b"\r\n\r\n", 1)
    if b" 101 " not in head.split(b"\r\n")[0]:
        print("handshake failed: " + head.decode(errors="replace"), file=sys.stderr); return 1
    data = rest
    deadline = time.time() + 5
    while time.time() < deadline:
        if len(data) >= 2:
            b1, b2 = data[0], data[1]
            opcode = b1 & 0x0F
            length = b2 & 0x7F
            off = 2
            if length == 126:
                if len(data) < 4: data += s.recv(4096); continue
                length = struct.unpack(">H", data[2:4])[0]; off = 4
            elif length == 127:
                if len(data) < 10: data += s.recv(4096); continue
                length = struct.unpack(">Q", data[2:10])[0]; off = 10
            if len(data) < off + length:
                data += s.recv(4096); continue
            payload = data[off:off+length]
            if opcode == 1:
                try:
                    msg = json.loads(payload.decode())
                except Exception as e:
                    print("bad hello json: %s" % e, file=sys.stderr); return 1
                typ = msg.get("type")
                if typ in ("hello", "state") or "settings" in msg:
                    print(json.dumps({"type": typ, "keys": sorted(msg.keys())}))
                    return 0
                print("unexpected hello payload: " + payload.decode(errors="replace")[:200], file=sys.stderr); return 1
            if opcode == 8:
                print("server closed before hello", file=sys.stderr); return 1
            data = data[off+length:]
        else:
            chunk = s.recv(4096)
            if not chunk:
                print("connection closed before hello", file=sys.stderr); return 1
            data += chunk
    print("timeout waiting for hello", file=sys.stderr)
    return 1

if __name__ == "__main__":
    sys.exit(main())
