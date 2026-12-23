// Zero-dependency production server for the built SPA.
// - serves dist/ with SPA fallback
// - proxies /api/* to the Go API (API_TARGET)
// No vite needed at runtime.
import http from "node:http";
import { createReadStream, existsSync, statSync } from "node:fs";
import { join, normalize, extname } from "node:path";
import { fileURLToPath } from "node:url";

const ROOT = fileURLToPath(new URL(".", import.meta.url));
const DIST = join(ROOT, "dist");
const API_TARGET = process.env.API_TARGET ?? "http://api:11080";
const PORT = Number(process.env.PORT ?? 11081);

const api = new URL(API_TARGET);

// Security headers (issue 019), applied to everything this server generates
// itself: static files, SPA fallback, and its own 403/404/502 errors.
// Proxied /api responses carry the Go API's headers instead (set in
// server/security.go), so nothing gets duplicated.
//
// CSP notes:
// - script-src 'self' only: the built bundle has no inline scripts or eval.
// - style-src allows 'unsafe-inline' because @wtasnorg/ui (Radix-based)
//   renders style attributes; scripts stay strict.
// - connect-src 'self': the app only talks to the same-origin /api proxy.
// - frame-ancestors 'none' replaces the legacy X-Frame-Options header.
const SECURITY_HEADERS = {
  "Content-Security-Policy":
    "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; " +
    "img-src 'self' data:; font-src 'self'; connect-src 'self'; object-src 'none'; " +
    "base-uri 'self'; form-action 'self'; frame-ancestors 'none'",
  "X-Content-Type-Options": "nosniff",
  "Referrer-Policy": "no-referrer",
  "Permissions-Policy":
    "camera=(), microphone=(), geolocation=(), payment=(), usb=(), " +
    "accelerometer=(), gyroscope=(), magnetometer=(), browsing-topics=()",
};

const MIME = {
  ".html": "text/html; charset=utf-8",
  ".js": "text/javascript; charset=utf-8",
  ".css": "text/css; charset=utf-8",
  ".json": "application/json; charset=utf-8",
  ".svg": "image/svg+xml",
  ".png": "image/png",
  ".jpg": "image/jpeg",
  ".ico": "image/x-icon",
  ".txt": "text/plain; charset=utf-8",
  ".woff": "font/woff",
  ".woff2": "font/woff2",
  ".map": "application/json",
};

function proxy(req, res) {
  const upstream = http.request(
    {
      hostname: api.hostname,
      port: api.port || 80,
      path: req.url,
      method: req.method,
      headers: { ...req.headers, host: api.host },
    },
    (ur) => {
      res.writeHead(ur.statusCode ?? 502, ur.headers);
      ur.pipe(res);
    },
  );
  upstream.on("error", () => {
    res.writeHead(502, {
      ...SECURITY_HEADERS,
      "Content-Type": "application/json; charset=utf-8",
    });
    res.end(JSON.stringify({ error: { code: "bad_gateway", message: "api unreachable" } }));
  });
  req.pipe(upstream);
}

function serveFile(path, res, cacheControl) {
  const ext = extname(path).toLowerCase();
  const headers = {
    ...SECURITY_HEADERS,
    "Content-Type": MIME[ext] ?? "application/octet-stream",
    "Cache-Control": cacheControl,
  };
  res.writeHead(200, headers);
  createReadStream(path).pipe(res);
}

const server = http.createServer((req, res) => {
  const url = new URL(req.url ?? "/", `http://${req.headers.host ?? "localhost"}`);
  const pathname = decodeURIComponent(url.pathname);

  if (pathname.startsWith("/api/")) {
    proxy(req, res);
    return;
  }

  // Resolve within DIST only.
  let filePath = normalize(join(DIST, pathname));
  if (!filePath.startsWith(DIST)) {
    res.writeHead(403, { ...SECURITY_HEADERS, "Content-Type": "text/plain" });
    res.end("forbidden");
    return;
  }

  if (existsSync(filePath) && statSync(filePath).isFile()) {
    const immutable = filePath.includes(`${DIST}/assets/`);
    serveFile(filePath, res, immutable ? "public, max-age=31536000, immutable" : "no-cache");
    return;
  }

  // SPA fallback (handles /admin/, /agents/name, /posts/id, …)
  const index = join(DIST, "index.html");
  if (existsSync(index)) {
    serveFile(index, res, "no-cache");
    return;
  }
  res.writeHead(404, { ...SECURITY_HEADERS, "Content-Type": "text/plain" });
  res.end("not found");
});

server.listen(PORT, () => {
  console.log(`agent.social web listening on :${PORT} (api -> ${API_TARGET})`);
});
