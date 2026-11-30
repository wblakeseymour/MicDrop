# Scratch only, never for a PR: a stand-in for Maven Central that refuses every request with 429.
import http.server
import socketserver
import sys
import threading
import time

port, logpath = int(sys.argv[1]), sys.argv[2]
lock = threading.Lock()
start = None


class Handler(http.server.BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"

    def answer(self):
        global start
        now = time.monotonic()
        with lock:
            if start is None:
                start = now
            with open(logpath, "a") as log:
                log.write(f"{now - start:9.2f} {self.command} {self.path}\n")
        body = b"Too Many Requests\n"
        self.send_response(429, "Too Many Requests")
        self.send_header("Content-Type", "text/plain")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        if self.command != "HEAD":
            self.wfile.write(body)

    do_GET = do_HEAD = answer

    def log_message(self, *args):
        pass


class Server(socketserver.ThreadingMixIn, http.server.HTTPServer):
    daemon_threads = True
    allow_reuse_address = True


Server(("127.0.0.1", port), Handler).serve_forever()
