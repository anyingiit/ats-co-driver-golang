#!/usr/bin/env node
'use strict';
const fs = require('fs');
const os = require('os');
const path = require('path');
const net = require('net');
const http = require('http');
const crypto = require('crypto');
const { spawn } = require('child_process');
const REPO = '/Users/user_laptop/Workspace/ats-co-driver';
const CLEAN = '/Users/user_laptop/Workspace/ats-co-driver-golang';
const WEB = process.env.P5_UI_WEB_DIR || path.join(REPO, 'src/packages/apps/codriver/web');
const EMBEDDED = process.env.P5_UI_EMBEDDED === '1';
const BIN = process.env.P5_UI_BIN || path.join(CLEAN, 'bin/ats-co-driver');
const EVID = path.join(REPO, 'docs/refactor/evidence/p5/ui/t1');
const { chromium } = require(path.join(REPO, 'src/node_modules/@playwright/test'));

function freePort() {
  return new Promise((resolve, reject) => {
    const s = net.createServer();
    s.listen(0, '127.0.0.1', () => { const p = s.address().port; s.close(() => resolve(p)); });
    s.on('error', reject);
  });
}
function sha256(s) { return crypto.createHash('sha256').update(s).digest('hex'); }
function writeJson(file, obj) { fs.mkdirSync(path.dirname(file), { recursive: true }); fs.writeFileSync(file, JSON.stringify(obj, null, 2) + '\n'); }

function testLayoutInit() {
  try { localStorage.setItem('dl.panelHidden', 'true'); } catch (e) {}
  var apply = function () {
    if (!document.head) { setTimeout(apply, 0); return; }
    var st = document.createElement('style');
    st.textContent = '#app{grid-template:"map" minmax(0,1fr) / 100% !important;} #console,#dock,#mapButtons{display:none !important;} #mapWrap{position:fixed !important;inset:0 !important;height:100dvh !important;} #map{position:absolute !important;inset:0 !important;}';
    document.head.appendChild(st);
  };
  apply();
}

function startFakePlugin() {
  return new Promise((resolve, reject) => {
    const http = require('http');
    const server = http.createServer((req, res) => { res.writeHead(426); res.end('websocket only'); });
    const sockets = new Set();
    server.on('upgrade', (req, socket) => {
      const key = req.headers['sec-websocket-key'] || '';
      const accept = crypto.createHash('sha1').update(key + '258EAFA5-E914-47DA-95CA-C5AB0DC85B11').digest('base64');
      socket.write('HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: ' + accept + '\r\n\r\n');
      sockets.add(socket);
      socket.on('close', () => sockets.delete(socket));
      socket.on('error', () => sockets.delete(socket));
    });
    server.on('error', reject);
    server.listen(0, '127.0.0.1', () => {
      const port = server.address().port;
      const send = function (obj) {
        const payload = Buffer.from(JSON.stringify(obj), 'utf8');
        const frame = payload.length < 126 ? Buffer.concat([Buffer.from([0x81, payload.length]), payload]) : Buffer.concat([Buffer.from([0x81, 126, payload.length >> 8, payload.length & 0xff]), payload]);
        for (const sk of sockets) sk.write(frame);
      };
      resolve({ port, send, close: () => { for (const sk of sockets) sk.destroy(); server.close(); }, sockets });
    });
  });
}

async function startServer(pluginWS) {
  const home = fs.mkdtempSync(path.join(os.tmpdir(), 'p5t1-home-'));
  fs.mkdirSync(path.join(home, 'data'), { recursive: true });
  fs.writeFileSync(path.join(home, 'data', 'settings.json'), '{}\n');
  fs.writeFileSync(path.join(home, 'data', 'favourites.json'), '{"list":[]}\n');
  fs.writeFileSync(path.join(home, 'data', 'job-windows.json'), '{"map":{}}\n');
  fs.writeFileSync(path.join(home, 'game.log.txt'), '');
  const args = ['--port=0', '--home=' + home, '--plugin-ws=' + (pluginWS || '')];
  if (!EMBEDDED) {
    args.push('--web-dir=' + WEB);
    args.push('--maplibre-dir=' + path.join(CLEAN, 'assets/maplibre'));
  }
  args.push('--map-dir=' + path.join(CLEAN, 'assets/golden/fixtures/mini-map/parser'));
  args.push('--graph-dir=' + path.join(CLEAN, 'assets/golden/fixtures/mini-map/gen'));
  args.push('server');
  const child = spawn(BIN, args, { cwd: CLEAN, env: { ...process.env, CODRIVER_TEST_MODE: '1', CODRIVER_HOME: home }, stdio: ['ignore', 'pipe', 'pipe'] });
  let out = '', err = '';
  child.stderr.on('data', d => { err += d.toString(); });
  const url = await new Promise((resolve, reject) => {
    const timer = setTimeout(() => reject(new Error('server ready timeout out=' + out.slice(-300) + ' err=' + err.slice(-300))), 30000);
    child.stdout.on('data', d => {
      out += d.toString();
      const m = out.match(/ready: open (http:\/\/[^\s]+)/);
      if (m) { clearTimeout(timer); resolve(m[1].replace(/\/$/, '')); }
    });
    child.on('exit', code => { clearTimeout(timer); reject(new Error('server exited code=' + code + ' out=' + out.slice(-300) + ' err=' + err.slice(-300))); });
  });
  return { child, url, home, logs: () => out + err, stop: async () => { try { child.kill('SIGTERM'); } catch (e) {} await new Promise(r => { const t = setTimeout(r, 3000); child.once('exit', () => { clearTimeout(t); r(); }); }); } };
}

function fakeWsInit(config) {
  return function (cfg) {
    var state = { sent: [], markerOptions: [], camera: [] };
    window.__p5 = state;
    var ml;
    Object.defineProperty(window, 'maplibregl', {
      configurable: true,
      get: function () { return ml; },
      set: function (v) {
        ml = v;
        if (!v) return;
        try {
          if (v.Marker) {
            var OM = v.Marker;
            var W = function (opts) {
              var o = Object.assign({}, opts || {});
              if (cfg.forceSubpixel === false) o.subpixelPositioning = false;
              state.markerOptions.push({ elementClass: o.element && o.element.className, subpixelPositioning: o.subpixelPositioning, opts: Object.keys(o) });
              return new OM(o);
            };
            W.prototype = OM.prototype;
            v.Marker = W;
          }
          if (v.Map) {
            var proto = v.Map.prototype;
            if (!proto.__p5Patched) {
              var orig = proto.jumpTo;
              proto.jumpTo = function (opts) {
                if (opts && typeof opts.bearing === 'number') state.camera.push({ bearing: opts.bearing, pitch: opts.pitch, padding: opts.padding, center: opts.center });
                return orig.call(this, opts);
              };
              proto.__p5Patched = true;
            }
          }
        } catch (e) { state.patchError = String(e && e.message || e); }
      },
    });
    function emit(ws, msg) { if (ws.readyState === 1 && typeof ws.onmessage === 'function') ws.onmessage({ data: JSON.stringify(msg) }); }
    class FakeWebSocket {
      constructor(url) {
        this.url = url; this.readyState = 0; this.onopen = null; this.onmessage = null; this.onclose = null;
        var self = this;
        var start = function () {
          if (self.readyState === 0) self.readyState = 1;
          if (typeof self.onopen === 'function') self.onopen();
          emit(self, { type: 'hello', settings: {}, route: cfg.route || null, suggestion: null });
          if (cfg.route) emit(self, { type: 'route', route: cfg.route });
          if (cfg.pos) {
            var frames = 0;
            var timer = setInterval(function () {
              frames++;
              var bearing = cfg.pos.bearingStart + cfg.pos.bearingStep * frames;
              emit(self, { type: 'pos', lngLat: cfg.pos.lngLat, p: cfg.pos.lngLat, h: 0.1, b: bearing, v: cfg.pos.speed || 2 });
              if (cfg.pos.count && frames >= cfg.pos.count) clearInterval(timer);
            }, cfg.pos.intervalMs || 16);
          }
          if (cfg.state) {
            setTimeout(function () {
              var timer = setInterval(function () { emit(self, cfg.state); }, cfg.state.intervalMs || 100);
              setTimeout(function () { clearInterval(timer); }, cfg.state.durationMs || 2500);
            }, cfg.state.startMs || 1300);
          }
        };
        setTimeout(function () {
          var wait = function () { if (typeof self.onmessage === 'function') start(); else setTimeout(wait, 20); };
          wait();
        }, 20);
      }
      send(data) { state.sent.push(String(data)); }
      close() { this.readyState = 3; if (typeof this.onclose === 'function') this.onclose(); }
    }
    FakeWebSocket.OPEN = 1; FakeWebSocket.CLOSED = 3;
    window.WebSocket = FakeWebSocket;
  };
}

function installSampler(page) {
  return page.addInitScript(function () {
    window.__p5Samples = [];
    window.__p5Sampling = true;
    function tick() {
      var el = (document.querySelector('.truck-marker') || (document.querySelector('.truckMarker') && document.querySelector('.truckMarker').closest('.maplibregl-marker')));
      if (el) {
        var r = el.getBoundingClientRect();
        window.__p5Samples.push({ x: r.x + r.width / 2, y: r.y + r.height / 2, t: performance.now() });
      }
      if (window.__p5Sampling) requestAnimationFrame(tick);
    }
    requestAnimationFrame(tick);
  });
}
async function sample(page, n) {
  return page.evaluate(async function (count) {
    var out = [];
    for (var i = 0; i < count; i++) {
      await new Promise(function (r) { requestAnimationFrame(r); });
      var el = (document.querySelector('.truck-marker') || (document.querySelector('.truckMarker') && document.querySelector('.truckMarker').closest('.maplibregl-marker')));
      var r = el.getBoundingClientRect();
      out.push({ x: r.x + r.width / 2, y: r.y + r.height / 2, t: performance.now() });
    }
    return out;
  }, n);
}
function metrics(frames) {
  var unique = new Set(frames.map(f => f.y.toFixed(3))).size;
  var maxd = 0, flips = 0;
  for (var i = 1; i < frames.length; i++) {
    var d = Math.abs(frames[i].y - frames[i - 1].y);
    if (d > maxd) maxd = d;
    if (d > 0.5) flips++;
  }
  var avg = frames.reduce((a, f) => a + f.y, 0) / frames.length;
  return { frames: frames.length, uniqueValues: unique, maxAdjacentPx: maxd, flips: flips, avgCenterY: avg, minY: Math.min(...frames.map(f => f.y)), maxY: Math.max(...frames.map(f => f.y)) };
}

async function scenarioBug1(server, negative) {
  const browser = await chromium.launch({ headless: true, args: ['--use-gl=angle', '--use-angle=swiftshader', '--enable-unsafe-swiftshader', '--disable-dev-shm-usage', '--no-sandbox'] });
  const context = await browser.newContext({ viewport: { width: 402, height: 791 }, deviceScaleFactor: 3, isMobile: true, hasTouch: true, colorScheme: 'dark', locale: 'en-US', timezoneId: 'Etc/UTC', reducedMotion: 'reduce' });
  const page = await context.newPage();
  const diagnostics = { errors: [], consoleErrors: [] };
  page.on('pageerror', e => diagnostics.errors.push(String(e && e.message || e)));
  page.on('console', m => { if (m.type() === 'error') diagnostics.consoleErrors.push(m.text()); });
  await page.addInitScript(testLayoutInit);
  await installSampler(page);
  const cfg = {
    forceSubpixel: negative ? false : undefined,
    route: { line: [[-100, 40], [-99.9, 40.05], [-99.8, 40.1]], stops: [] },
    pos: { lngLat: [-100, 40], bearingStart: 0, bearingStep: 0.02, speed: 2.5, count: 600, intervalMs: 16 },
  };
  await page.addInitScript(fakeWsInit(cfg), cfg);
  await page.goto(server.url + '/', { waitUntil: 'domcontentloaded' });
  await page.waitForFunction(() => !!(document.querySelector('.truck-marker') || document.querySelector('.truckMarker')), null, { timeout: 20000 });
  const frames = await sample(page, 239);
  const m = metrics(frames);
  const layout = await page.evaluate(() => ({ inner: [innerWidth, innerHeight], map: document.getElementById('map').clientHeight, app: document.getElementById('app').getBoundingClientRect().height, appStyle: getComputedStyle(document.getElementById('app')).gridTemplate, dock: document.getElementById('dock') ? getComputedStyle(document.getElementById('dock')).display : null, console: document.getElementById('console') ? getComputedStyle(document.getElementById('console')).display : null }));
  const screenshot = path.join(EVID, negative ? 'bug1-negative.png' : 'bug1-main.png');
  await page.screenshot({ path: screenshot });
  const markerOptions = await page.evaluate(() => window.__p5.markerOptions);
  const camera = await page.evaluate(() => window.__p5.camera.slice(-5));
  const res = { scenario: negative ? 'BUG1-negative' : 'BUG1-main', viewport: { width: 402, height: 791, dpr: 3 }, ...m, layout, markerOptions, diagnostics, screenshot, cameraTail: camera, framesRaw: frames.slice(0, 5), framesFile: 'frames-' + (negative ? 'negative' : 'main') + '.json' };
  writeJson(path.join(EVID, res.framesFile), frames);
  await context.close();
  await browser.close();
  return res;
}
async function scenarioBug2Client(server) {
  const browser = await chromium.launch({ headless: true, args: ['--use-gl=angle', '--use-angle=swiftshader', '--enable-unsafe-swiftshader', '--disable-dev-shm-usage', '--no-sandbox'] });
  const context = await browser.newContext({ viewport: { width: 402, height: 791 }, deviceScaleFactor: 3, isMobile: true, hasTouch: true, colorScheme: 'dark', locale: 'en-US', timezoneId: 'Etc/UTC', reducedMotion: 'reduce' });
  const page = await context.newPage();
  await page.addInitScript(testLayoutInit);
  const cfg = {
    route: null,
    pos: { lngLat: [-100, 40], bearingStart: 123.4, bearingStep: 0, speed: 1, count: 120, intervalMs: 16 },
    state: { startMs: 1600, intervalMs: 100, durationMs: 2200, type: 'state', posBearing: 200, ch: {}, truck: { speedMps: 1 }, fuel: { amount: 100, pct: 50 }, paused: false },
  };
  await page.addInitScript(fakeWsInit(cfg), cfg);
  await page.goto(server.url + '/', { waitUntil: 'domcontentloaded' });
  await page.waitForFunction(() => window.__p5 && window.__p5.camera.length > 0, null, { timeout: 20000 });
  await page.waitForTimeout(4500);
  const data = await page.evaluate(() => ({ camera: window.__p5.camera, markerOptions: window.__p5.markerOptions, errors: window.__p5.patchError || null }));
  const bearings = data.camera.map(c => c.bearing);
  const res = {
    scenario: 'BUG2-client',
    cameraCalls: bearings.length,
    firstBearing: bearings[0],
    lastBearing: bearings[bearings.length - 1],
    bearings: bearings.slice(0, 12),
    markerOptions: data.markerOptions,
    patchError: data.errors,
    hasLegacy324: bearings.some(b => Math.abs(b - 324) < 0.5),
    posUsesB: bearings.some(b => Math.abs(b - 123.4) < 0.5),
    stateFallbackUsesPosBearing: bearings.some(b => Math.abs(b - 200) < 0.5),
  };
  await context.close();
  await browser.close();
  return res;
}
async function scenarioBug2Wire() {
  const plugin = await startFakePlugin();
  const server = await startServer('ws://127.0.0.1:' + plugin.port + '/ws');
  try {
    const ws = new WebSocket(server.url.replace(/^http/, 'ws') + '/ws');
    const messages = [];
    ws.onmessage = ev => { try { messages.push(JSON.parse(ev.data)); } catch (e) {} };
    await new Promise((resolve, reject) => { const t = setTimeout(() => resolve(), 2000); ws.onopen = () => { clearTimeout(t); resolve(); }; ws.onerror = e => reject(new Error('dashboard ws error')); });
    const frameWithPos = { game: 'ats 1.8', paused: false, ch: { 'truck.speed': 2.5, 'truck.world.placement': { pos: [-100000, 10, 20000], rot: [0.1, 0, 0] }, 'game.time': 500, 'truck.fuel.amount': 450, 'truck.engine.enabled': 1 }, cfg: {} };
    const frameNoPos = { game: 'ats 1.8', paused: false, ch: { 'truck.speed': 3.5, 'game.time': 501 }, cfg: {} };
    const deadline = Date.now() + 6000;
    let pos = null, state = null;
    while (Date.now() < deadline) {
      plugin.send(frameWithPos);
      await new Promise(r => setTimeout(r, 100));
      const p = messages.filter(m => m.type === 'pos').pop();
      const st = messages.filter(m => m.type === 'state').pop();
      if (p) pos = p;
      if (st && st.posBearing != null) { state = st; break; }
    }
    const statePosBearing = state ? state.posBearing : null;
    const posB = pos ? pos.b : null;
    const same = posB !== null && statePosBearing !== null && Math.abs(posB - statePosBearing) <= 0.5;
    plugin.send(frameNoPos);
    await new Promise(r => setTimeout(r, 500));
    const after = messages.filter(m => m.type === 'state').pop();
    const absent = !after || !Object.prototype.hasOwnProperty.call(after, 'posBearing');
    const result = { scenario: 'BUG2-wire', pos, statePosBearing, sameFrameDiff: posB !== null && statePosBearing !== null ? Math.abs(posB - statePosBearing) : null, same, posBearingOmittedWithoutPosition: absent, stateAfterNoPos: after, dashboardMessages: messages.slice(0, 8) };
    writeJson(path.join(EVID, 'bug2-wire.json'), result);
    ws.close();
    return result;
  } finally {
    plugin.close();
    await server.stop();
  }
}

async function scenarioStatic(server) {
  const paths = ['/', '/index.html', '/connect.html', '/setup.html', '/manifest.webmanifest', '/app.css', '/app.js', '/widgets.js', '/maplibre/maplibre-gl.js', '/maplibre/maplibre-gl.css', '/icon.svg'];
  const results = [];
  for (const p of paths) {
    const url = server.url + p;
    const res = await fetch(url, { redirect: 'follow' });
    const body = Buffer.from(await res.arrayBuffer());
    results.push({ path: p, finalUrl: res.url, status: res.status, contentType: res.headers.get('content-type'), bytes: body.length, sha256: sha256(body) });
  }
  const manifestRes = await fetch(server.url + '/manifest.webmanifest');
  const manifestText = await manifestRes.text();
  let manifest = null; try { manifest = JSON.parse(manifestText); } catch (e) {}
  const indexRes = await fetch(server.url + '/index.html');
  const index = await indexRes.text();
  const checks = {
    all200: results.every(r => r.status === 200),
    manifest: manifest && !!manifest.name && !!manifest.start_url,
    indexReferencesAppJs: index.includes('app.js'),
    indexReferencesWidgets: index.includes('widgets.js'),
    indexReferencesMaplibre: index.includes('maplibre-gl.js'),
    hasManifestLink: index.includes('manifest.webmanifest'),
    statuses: results.map(r => ({ path: r.path, status: r.status, type: r.contentType })),
  };
  const out = { scenario: 'static-pwa', server: server.url, results, manifest, checks };
  writeJson(path.join(EVID, 'static-pwa.json'), out);
  return out;
}

async function scenarioBug2Formula() {
  const data = JSON.parse(fs.readFileSync(path.join(REPO, 'docs/refactor/evidence/bug2-bearing-samples.json'), 'utf8'));
  const samples = data.straightSamples || [];
  const N = 0.6304776973154274, LNG0 = -96;
  const residuals = samples.map(s => { const predicted = ((s.trueBearing - s.gridHeading - N * (s.lngLat[0] - LNG0) + 540) % 360) - 180; return predicted; });
  const maxAbs = Math.max(...residuals.map(Math.abs));
  const mean = residuals.reduce((a, b) => a + b, 0) / residuals.length;
  const std = Math.sqrt(residuals.reduce((a, b) => a + (b - mean) * (b - mean), 0) / residuals.length);
  const result = { scenario: 'BUG2-formula', samples: samples.length, N, lng0: LNG0, maxAbs, mean, std, pass: samples.length === 357 && maxAbs < 1.5 && Math.abs(mean) <= 0.10 && std <= 0.60 };
  writeJson(path.join(EVID, 'bug2-formula.json'), result);
  return result;
}

async function main() {
  const mode = process.argv[2] || 'all';
  fs.mkdirSync(EVID, { recursive: true });
  const server = await startServer();
  try {
    const result = { schema: 'p5-ui-t1-run/v1', generated: new Date().toISOString(), binary: BIN, binarySha256: sha256(fs.readFileSync(BIN)), web: EMBEDDED ? 'embedded (go:embed)' : WEB, mode };
    if (mode === 'bug1-main' || mode === 'all') result.bug1Main = await scenarioBug1(server, false);
    if (mode === 'bug1-negative' || mode === 'all') result.bug1Negative = await scenarioBug1(server, true);
    if (mode === 'bug2-client' || mode === 'all') result.bug2Client = await scenarioBug2Client(server);
    if (mode === 'static') result.static = await scenarioStatic(server);
    if (mode === 'bug2-wire') result.bug2Wire = await scenarioBug2Wire();
    if (mode === 'bug2-formula') result.bug2Formula = await scenarioBug2Formula();
    writeJson(path.join(EVID, 'run-' + mode + '.json'), result);
    console.log(JSON.stringify(result, null, 2));
  } finally {
    await server.stop();
  }
}
main().catch(e => { console.error('p5-t1 runner failed:', e && e.stack || e); process.exit(1); });
