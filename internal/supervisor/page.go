package supervisor

// indexPage is the embedded control page: a dumb terminal over the control API.
// All authority lives in the Go state machine; the page only renders JSON and
// posts actions, so there is nothing to pixel-test (ADR-037).
const indexPage = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ATS Co-Driver — control</title>
<style>
  :root { color-scheme: light dark; }
  body { font: 15px/1.5 -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; margin: 0; padding: 24px; background: #0f1115; color: #e7e9ee; }
  h1 { font-size: 18px; margin: 0 0 4px; }
  .sub { color: #9aa1ad; margin-bottom: 20px; }
  .state { display: inline-block; padding: 2px 10px; border-radius: 999px; font-size: 13px; font-weight: 600; }
  .state.serving { background: #16351f; color: #6ee7a0; }
  .state.waiting-for-game { background: #1d2b3a; color: #7cc4ff; }
  .state.starting, .state.recovering { background: #3a3218; color: #f0cf6b; }
  .state.degraded { background: #3a2418; color: #ffb27a; }
  .state.failed { background: #3a1a1a; color: #ff8b8b; }
  .state.stopping, .state.stopped { background: #262a33; color: #b9c0cc; }
  table { border-collapse: collapse; width: 100%; max-width: 860px; }
  th, td { text-align: left; padding: 8px 10px; border-bottom: 1px solid #262a33; font-variant-numeric: tabular-nums; }
  th { color: #9aa1ad; font-weight: 600; font-size: 13px; text-transform: uppercase; letter-spacing: .04em; }
  .row-actions { margin-top: 20px; display: flex; gap: 10px; flex-wrap: wrap; }
  button { font: inherit; padding: 8px 14px; border-radius: 8px; border: 1px solid #39404d; background: #1a1e26; color: #e7e9ee; cursor: pointer; }
  button:hover { background: #222834; }
  button.danger { border-color: #5a2a2a; color: #ffb3b3; }
  .hint { margin-top: 24px; color: #9aa1ad; max-width: 860px; }
  code { background: #1a1e26; padding: 1px 5px; border-radius: 4px; }
</style>
</head>
<body>
<h1>ATS Co-Driver</h1>
<div class="sub">Closing the terminal/console window that started Co-Driver stops everything. This page is only a view; it is safe to close.</div>
<div>Status: <span id="state" class="state starting">starting</span> <span id="meta" class="sub"></span></div>
<table>
  <thead><tr><th>Child</th><th>State</th><th>PID</th><th>Uptime</th><th>Restarts</th><th>Last error</th></tr></thead>
  <tbody id="children"></tbody>
</table>
<div class="row-actions">
  <button data-action="restart/sidecar">Restart plugin sidecar</button>
  <button data-action="restart/server">Restart dashboard server</button>
  <button data-action="retry">Retry after failure</button>
  <button class="danger" data-action="shutdown">Quit Co-Driver</button>
</div>
<div class="hint">
  Order does not matter: you can start American Truck Simulator before or after Co-Driver.
  The first plugin install needs the game closed; the page asks you to close it and retry.
  No service is installed, nothing starts at login, and closing the window leaves nothing running.
</div>
<script>
(function () {
  var el = document.getElementById('state');
  var meta = document.getElementById('meta');
  var tbody = document.getElementById('children');
  function fmtMs(ms) {
    if (!ms) return '—';
    var s = Math.floor(ms / 1000), m = Math.floor(s / 60), h = Math.floor(m / 60);
    if (h) return h + 'h ' + (m % 60) + 'm';
    if (m) return m + 'm ' + (s % 60) + 's';
    return s + 's';
  }
  function render(h) {
    el.textContent = h.state;
    el.className = 'state ' + h.state;
    meta.textContent = 'v' + h.version + ' · pid ' + h.pid + ' · dashboard :' + h.serverPort + ' · control :' + h.controlPort;
    tbody.innerHTML = '';
    (h.children || []).forEach(function (c) {
      var tr = document.createElement('tr');
      [c.name, c.state, c.pid || '—', fmtMs(c.uptimeMs), c.restarts || 0, c.lastError || '—'].forEach(function (v) {
        var td = document.createElement('td');
        td.textContent = String(v);
        tr.appendChild(td);
      });
      tbody.appendChild(tr);
    });
  }
  function poll() {
    fetch('api/health', { cache: 'no-store' }).then(function (r) { return r.json(); }).then(render).catch(function () {});
  }
  poll();
  setInterval(poll, 1000);
  document.querySelectorAll('button[data-action]').forEach(function (b) {
    b.addEventListener('click', function () {
      var action = b.getAttribute('data-action');
      fetch('api/' + action, { method: 'POST' }).then(poll).catch(function () {});
    });
  });
})();
</script>
</body>
</html>
`
