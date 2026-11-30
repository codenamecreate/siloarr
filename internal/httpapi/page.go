package httpapi

func calendarPageHTML() string {
	return `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>Siloarr</title>
  <style>
    :root {
      color-scheme: dark light;
      font-family: system-ui, sans-serif;
      --sonarr: #35c5f4;
      --sonarr-dim: #1a4a5c;
      --radarr: #ffc230;
      --radarr-dim: #5c4a14;
    }
    body { margin: 0; padding: 0; background: #0f1115; color: #e8eaed; }
    .app-shell { display: flex; min-height: 100vh; width: 100%; }
    .app-shell.embed { display: block; }
    .silo-nav {
      width: 15rem; flex-shrink: 0; box-sizing: border-box;
      background: #12151a; border-right: 1px solid #2a2f38;
      padding: 1rem .75rem; display: flex; flex-direction: column; gap: .25rem;
      position: sticky; top: 0; align-self: flex-start; min-height: 100vh;
    }
    .app-shell.embed .silo-nav { display: none; }
    .silo-brand {
      font-weight: 700; font-size: 1.05rem; color: #e8eaed; text-decoration: none;
      padding: .4rem .5rem; margin-bottom: .25rem;
    }
    .silo-brand:hover { color: #fff; }
    .silo-nav-section { display: flex; flex-direction: column; gap: .1rem; margin-top: .35rem; }
    .silo-nav-heading {
      font-size: .68rem; text-transform: uppercase; letter-spacing: .05em; color: #6b7280;
      padding: .55rem .5rem .2rem; font-weight: 600;
    }
    .silo-nav a {
      color: #bdc1c6; text-decoration: none; font-size: .875rem;
      padding: .45rem .5rem; border-radius: .35rem;
    }
    .silo-nav a:hover { background: #1f242c; color: #fff; }
    .silo-nav a.active { background: #2a3140; color: #fff; font-weight: 600; }
    .silo-main { flex: 1; min-width: 0; padding: 1.25rem; overflow: auto; }
    .app-shell.embed .silo-main { max-width: 72rem; margin: 0 auto; }
    @media (max-width: 720px) {
      .app-shell { flex-direction: column; }
      .silo-nav {
        width: 100%; min-height: 0; position: static; flex-direction: row; flex-wrap: wrap;
        align-items: center; gap: .25rem .5rem; border-right: 0; border-bottom: 1px solid #2a2f38;
      }
      .silo-nav-section { flex-direction: row; flex-wrap: wrap; align-items: center; margin-top: 0; }
      .silo-nav-heading { padding: .35rem .25rem; width: 100%; }
    }
    html[data-theme="light"] body { background: #f3f4f6; color: #1f2937; }
    html[data-theme="light"] .silo-nav { background: #fff; border-color: #e5e7eb; }
    html[data-theme="light"] .silo-brand { color: #111827; }
    html[data-theme="light"] .silo-nav a { color: #4b5563; }
    html[data-theme="light"] .silo-nav a:hover { background: #f3f4f6; color: #111827; }
    html[data-theme="light"] .silo-nav a.active { background: #e5e7eb; color: #111827; }
    html[data-theme="light"] .sub, html[data-theme="light"] #status, html[data-theme="light"] .empty,
    html[data-theme="light"] .legend, html[data-theme="light"] .meta, html[data-theme="light"] .day h2 { color: #6b7280; }
    html[data-theme="light"] .card, html[data-theme="light"] .toggle button,
    html[data-theme="light"] .month-nav button { background: #fff; border-color: #e5e7eb; color: #1f2937; }
    html[data-theme="light"] .card:hover { background: #f9fafb; }
    html[data-theme="light"] .cal-cell { background: #fff; }
    html[data-theme="light"] .cal-cell.outside { background: #f9fafb; }
    html[data-theme="light"] .cal-dow { background: #f3f4f6; }
    html[data-theme="light"] .cal-grid { background: #e5e7eb; border-color: #e5e7eb; }
    .wrap { max-width: 56rem; margin: 0 auto; }
    .wrap.calendar-active { max-width: 72rem; }
    h1 { font-size: 1.35rem; font-weight: 600; margin: 0 0 .25rem; }
    .sub { color: #9aa0a6; font-size: .875rem; margin-bottom: 1rem; }
    .legend { display: flex; flex-wrap: wrap; gap: .75rem 1.25rem; align-items: center; margin-bottom: 1rem; font-size: .8rem; color: #9aa0a6; }
    .legend-group { display: flex; flex-wrap: wrap; gap: .75rem 1rem; align-items: center; }
    .legend-item { display: inline-flex; align-items: center; gap: .35rem; font-weight: 500; }
    .legend-item.app-sonarr { color: var(--sonarr); }
    .legend-item.app-radarr { color: var(--radarr); }
    .legend-sep { width: 1px; height: 1.1rem; background: #3c4043; }
    .legend-status .dot { width: .55rem; height: .55rem; border-radius: 2px; display: inline-block; margin-right: .25rem; vertical-align: middle; }
    .dot.st-downloaded { background: #6fbf73; }
    .dot.st-missing { background: #e6c84a; }
    .dot.st-unmonitored { background: #6b7280; }
    .arr-icon { width: 1.05rem; height: 1.05rem; flex-shrink: 0; display: block; }
    .source-tag { display: inline-flex; align-items: center; gap: .25rem; vertical-align: middle; }
    .source-tag.app-sonarr { color: var(--sonarr); }
    .source-tag.app-radarr { color: var(--radarr); }
    .toolbar { display: flex; flex-wrap: wrap; gap: .5rem; align-items: center; margin-bottom: 1rem; }
    .toggle { display: inline-flex; border: 1px solid #3c4043; border-radius: .5rem; overflow: hidden; }
    .toggle button { border: 0; background: #1a1d23; color: #bdc1c6; padding: .4rem .85rem; cursor: pointer; font-size: .85rem; }
    .toggle button.active { background: #394457; color: #fff; }
    .err { background: #3b1214; border: 1px solid #8b3a3f; color: #f5c2c7; padding: .75rem 1rem; border-radius: .5rem; margin-bottom: 1rem; font-size: .875rem; }
    .day { margin-bottom: 1.5rem; }
    .day h2 { font-size: .95rem; color: #bdc1c6; margin: 0 0 .5rem; font-weight: 600; }
    .card { display: flex; gap: .75rem; padding: .65rem .75rem; background: #1a1d23; border-radius: .5rem; margin-bottom: .5rem; align-items: flex-start; text-decoration: none; color: inherit; cursor: pointer; border: 1px solid transparent; border-left-width: 3px; }
    .card.app-sonarr { border-left-color: var(--sonarr); background: linear-gradient(90deg, var(--sonarr-dim) 0%, #1a1d23 12%); }
    .card.app-radarr { border-left-color: var(--radarr); background: linear-gradient(90deg, var(--radarr-dim) 0%, #1a1d23 12%); }
    .card:hover { border-color: #4a5568; background: #21262d; }
    .card.app-sonarr:hover { border-left-color: var(--sonarr); background: #21262d; }
    .card.app-radarr:hover { border-left-color: var(--radarr); background: #21262d; }
    .card-title-row { display: flex; align-items: center; gap: .4rem; }
    .card img { width: 2.5rem; height: 3.75rem; object-fit: cover; border-radius: .25rem; background: #2a2f38; flex-shrink: 0; }
    .title { font-weight: 600; font-size: .9rem; }
    .meta { font-size: .8rem; color: #9aa0a6; margin-top: .15rem; }
    .badge { display: inline-block; font-size: .7rem; padding: .1rem .35rem; border-radius: .25rem; background: #2d333b; margin-right: .35rem; }
    .badge-kind { background: #2d333b; }
    .badge-status-downloaded { background: #1e4620; color: #b7e4b8; }
    .badge-status-missing { background: #4a3f1a; color: #f5e6a8; }
    .badge-status-unmonitored { background: #2d333b; color: #9aa0a6; }
    .badge-status-downloading { background: #1a3a4a; color: #8fd3f4; }
    .badge-silo { background: #2b3d6b; color: #c5d4ff; }
    .badge-release { background: #332b1a; color: #f0d48a; }
    .filter-bar { display: flex; flex-wrap: wrap; gap: .35rem; margin-bottom: .75rem; }
    .filter-bar button { border: 1px solid #3c4043; background: #1a1d23; color: #bdc1c6; border-radius: 999px; padding: .25rem .6rem; font-size: .75rem; cursor: pointer; }
    .filter-bar button.active { background: #394457; color: #fff; }
    .tabs { display: flex; flex-wrap: wrap; gap: .35rem; margin-bottom: 1rem; }
    .tabs button { border: 1px solid #3c4043; background: #12151a; color: #bdc1c6; border-radius: .35rem; padding: .4rem .75rem; font-size: .82rem; cursor: pointer; }
    .tabs button.active { background: #2a3140; color: #fff; font-weight: 600; }
    .health-ok { color: #6fbf73; }
    .health-bad { color: #f5c2c7; }
    .empty { color: #9aa0a6; font-size: .9rem; }
    #status { font-size: .8rem; color: #9aa0a6; margin-bottom: .75rem; }
    .month-nav { display: none; align-items: center; gap: .5rem; margin-left: auto; }
    .wrap.calendar-active .month-nav { display: flex; }
    .month-nav button { border: 1px solid #3c4043; background: #1a1d23; color: #e8eaed; border-radius: .35rem; padding: .35rem .65rem; cursor: pointer; font-size: .85rem; }
    .month-nav .month-label { min-width: 9rem; text-align: center; font-weight: 600; font-size: .9rem; }
    .cal-grid { display: grid; grid-template-columns: repeat(7, 1fr); gap: 1px; background: #3c4043; border: 1px solid #3c4043; border-radius: .5rem; overflow: hidden; }
    .cal-dow { background: #1a1d23; padding: .4rem; text-align: center; font-size: .7rem; font-weight: 600; color: #9aa0a6; text-transform: uppercase; }
    .cal-cell { background: #12151a; min-height: 5.5rem; padding: .35rem; vertical-align: top; }
    .cal-cell.outside { background: #0f1115; opacity: .55; }
    .cal-cell.today { box-shadow: inset 0 0 0 2px #5c7cfa; }
    .cal-day-num { font-size: .75rem; font-weight: 600; color: #bdc1c6; margin-bottom: .25rem; }
    .cal-cell.outside .cal-day-num { color: #6b7280; }
    .cal-pill { display: flex; align-items: center; gap: .2rem; font-size: .65rem; line-height: 1.25; padding: .15rem .25rem; margin-bottom: .2rem; border-radius: .2rem; background: #2a3140; color: #e8eaed; text-decoration: none; border-left: 3px solid #6b7280; min-width: 0; }
    .cal-pill:hover { background: #394457; }
    .cal-pill.app-sonarr { border-left-color: var(--sonarr); background: #1e2a32; }
    .cal-pill.app-radarr { border-left-color: var(--radarr); background: #2a2618; }
    .cal-pill .cal-pill-text { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; flex: 1; min-width: 0; }
    .cal-pill .st-dot { width: .35rem; height: .35rem; border-radius: 50%; flex-shrink: 0; margin-left: auto; }
    .cal-pill .st-dot.st-downloaded { background: #6fbf73; }
    .cal-pill .st-dot.st-missing { background: #e6c84a; }
    .cal-pill .st-dot.st-unmonitored { background: #6b7280; }
    .cal-more { font-size: .65rem; color: #9aa0a6; padding: .1rem .25rem; }
  </style>
</head>
<body>
  <div class="app-shell" id="app-shell">
    <nav class="silo-nav" id="silo-nav" aria-label="Silo navigation">
      <a class="silo-brand" href="/">Silo</a>
      <div class="silo-nav-section" aria-label="Main">
        <a href="/">Home</a>
        <a href="/calendar">Calendar</a>
        <a href="/collections">Collections</a>
        <a href="/watchlist">Watchlist</a>
      </div>
      <div class="silo-nav-section" aria-label="Apps">
        <span class="silo-nav-heading">Apps</span>
        <a href="./" class="active" aria-current="page">Siloarr</a>
      </div>
      <div class="silo-nav-section" aria-label="Account">
        <a href="/settings/account">Settings</a>
      </div>
    </nav>
    <main class="silo-main">
  <div class="wrap">
    <h1>Siloarr</h1>
    <p class="sub">Upcoming episodes and movies from Sonarr and Radarr. Click a row to open it in the matching *arr app.</p>
    <div class="tabs" role="tablist" aria-label="Pages">
      <button type="button" class="active" data-tab="calendar" id="tab-calendar">Calendar</button>
      <button type="button" data-tab="downloads" id="tab-downloads">Downloads</button>
      <button type="button" data-tab="wanted" id="tab-wanted">Missing</button>
      <button type="button" data-tab="health" id="tab-health">Health</button>
      <button type="button" data-tab="prowlarr" id="tab-prowlarr">Prowlarr</button>
      <button type="button" data-tab="digest" id="tab-digest">Digest</button>
    </div>
    <div class="toolbar" id="toolbar-calendar">
      <div class="toggle" role="group" aria-label="View mode">
        <button type="button" id="view-calendar" class="active">Calendar</button>
        <button type="button" id="view-list">List</button>
      </div>
      <div class="filter-bar" id="filter-bar">
        <button type="button" data-filter="kind" data-value="all" class="active">All</button>
        <button type="button" data-filter="kind" data-value="episode">TV</button>
        <button type="button" data-filter="kind" data-value="movie">Movies</button>
        <button type="button" data-filter="status" data-value="downloaded">Downloaded</button>
        <button type="button" data-filter="status" data-value="missing">Missing</button>
        <button type="button" data-filter="status" data-value="downloading">Downloading</button>
        <button type="button" data-filter="status" data-value="unmonitored">Unmonitored</button>
      </div>
      <div class="month-nav" aria-label="Month">
        <button type="button" id="month-prev" title="Previous month">←</button>
        <span class="month-label" id="month-label"></span>
        <button type="button" id="month-next" title="Next month">→</button>
      </div>
    </div>
    <div class="legend" aria-label="Color key">
      <div class="legend-group">
        <span class="legend-item app-sonarr" id="legend-sonarr-icon"></span>
        <span class="legend-item app-radarr" id="legend-radarr-icon"></span>
      </div>
      <span class="legend-sep" aria-hidden="true"></span>
      <div class="legend-group legend-status">
        <span><span class="dot st-downloaded"></span>Downloaded</span>
        <span><span class="dot st-missing"></span>Missing</span>
        <span><span class="dot st-unmonitored"></span>Unmonitored</span>
      </div>
    </div>
    <div id="status">Loading…</div>
    <div id="errors"></div>
    <div id="calendar"></div>
  </div>
    </main>
  </div>
  <script>
    (function initShell() {
      var params = new URLSearchParams(window.location.search);
      var theme = params.get('theme');
      if (theme === 'light' || theme === 'dark') {
        document.documentElement.dataset.theme = theme;
      }
      var shell = document.getElementById('app-shell');
      if (!shell) return;
      if (params.get('embed') === '1' || window.parent !== window) {
        shell.classList.add('embed');
      }
    })();
    const VIEW_KEY = 'siloarr-view';
    const MONTH_KEY = 'siloarr-month';
    const MAX_PILLS = 4;
    function esc(s) {
      return String(s).replace(/[&<>"']/g, function (c) {
        return ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]);
      });
    }
    function arrApp(item) {
      if (item.arr_app === 'sonarr' || item.arr_app === 'radarr') return item.arr_app;
      return item.kind === 'movie' ? 'radarr' : 'sonarr';
    }
    function arrIconSVG(app) {
      if (app === 'radarr') {
        return '<svg class="arr-icon" viewBox="0 0 24 24" aria-hidden="true"><path fill="currentColor" d="M12 2 4 6.5v7.2c0 5.2 3.6 10 8 11.3 4.4-1.3 8-6.1 8-11.3V6.5L12 2zm0 2.4 6 3.3v5.8c0 3.7-2.5 7.2-6 8.3-3.5-1.1-6-4.6-6-8.3V7.7l6-3.3zM12 11a2 2 0 1 0 0 4 2 2 0 0 0 0-4z"/></svg>';
      }
      return '<svg class="arr-icon" viewBox="0 0 24 24" aria-hidden="true"><path fill="currentColor" d="M12 2a10 10 0 1 0 0 20 10 10 0 0 0 0-20zm0 2a8 8 0 1 1 0 16 8 8 0 0 1 0-16z"/><circle cx="12" cy="12" r="2.5" fill="currentColor"/><path fill="currentColor" d="M12 5v2M12 17v2M5 12h2M17 12h2M7.05 7.05l1.42 1.42M15.53 15.53l1.42 1.42M7.05 16.95l1.42-1.42M15.53 8.47l1.42-1.42" opacity=".85"/></svg>';
    }
    function sourceLabel(item) {
      const app = arrApp(item);
      const name = item.source || (app === 'radarr' ? 'Radarr' : 'Sonarr');
      return '<span class="source-tag app-' + esc(app) + '">' + arrIconSVG(app) + '<span>' + esc(name) + '</span></span>';
    }
    function posterSrc(item) {
      return item.poster_proxy || item.poster_url || '';
    }
    function statusBadge(item) {
      const label = { downloaded: 'Downloaded', missing: 'Missing', unmonitored: 'Unmonitored', downloading: 'Downloading' }[item.status] || item.status || '';
      if (!label) return '';
      const cls = 'badge badge-status-' + (item.status || 'missing');
      let extra = '';
      if (item.release_type) extra += '<span class="badge badge-release">' + esc(item.release_type) + '</span>';
      if (item.in_library && item.silo_url) {
        extra += '<a class="badge badge-silo" href="' + esc(item.silo_url) + '">In Silo</a>';
      } else if (item.in_library) {
        extra += '<span class="badge badge-silo">In Silo</span>';
      }
      if (item.downloading && item.download_percent > 0) {
        extra += '<span class="badge badge-status-downloading">' + Math.round(item.download_percent) + '%</span>';
      }
      return extra + '<span class="' + esc(cls) + '">' + esc(label) + '</span>';
    }
    const filters = { kind: 'all', status: null };
    function passesFilters(item) {
      if (filters.kind !== 'all' && item.kind !== filters.kind) return false;
      if (filters.status && item.status !== filters.status) return false;
      return true;
    }
    function filterEvents(events) {
      return (events || []).map(function (day) {
        return { date: day.date, items: (day.items || []).filter(passesFilters) };
      }).filter(function (day) { return day.items.length; });
    }
    function metaText(item) {
      const parts = [];
      if (item.kind === 'episode') {
        if (item.season_number != null && item.episode_number != null) {
          parts.push('S' + item.season_number + 'E' + item.episode_number);
        }
        if (item.episode_title) parts.push(item.episode_title);
      }
      return parts.join(' · ');
    }
    function renderCard(item, showDate) {
      const app = arrApp(item);
      const psrc = posterSrc(item);
      const img = psrc
        ? '<img src="' + esc(psrc) + '" alt="" loading="lazy" />'
        : '<img alt="" />';
      const href = item.arr_url || '#';
      const dateLine = showDate && item.air_date ? '<div class="meta">' + esc(item.air_date) + '</div>' : '';
      const tag = item.arr_url ? 'a' : 'article';
      const extra = item.arr_url ? ' href="' + esc(href) + '" target="_blank" rel="noopener noreferrer"' : '';
      const meta = metaText(item);
      const timeLine = item.air_time_local ? esc(item.air_time_local) + ' · ' : '';
      const metaLine = '<div class="meta"><span class="badge badge-kind">' + esc(item.kind) + '</span>' +
        statusBadge(item) + (meta ? esc(meta) + ' · ' : timeLine) + sourceLabel(item) + '</div>';
      return '<' + tag + ' class="card app-' + esc(app) + '"' + extra + '>' + img +
        '<div><div class="card-title-row title">' + arrIconSVG(app) + '<span>' + esc(item.title) + '</span></div>' +
        dateLine + metaLine + '</div></' + tag + '>';
    }
    function itemsByDate(events) {
      const map = {};
      (events || []).forEach(function (day) {
        map[day.date] = day.items || [];
      });
      return map;
    }
    function pad2(n) { return n < 10 ? '0' + n : String(n); }
    function ymd(d) { return d.getFullYear() + '-' + pad2(d.getMonth() + 1) + '-' + pad2(d.getDate()); }
    function firstOfMonth(d) { return new Date(d.getFullYear(), d.getMonth(), 1); }
    function loadDisplayMonth() {
      const saved = localStorage.getItem(MONTH_KEY);
      if (saved && /^\d{4}-\d{2}$/.test(saved)) {
        const p = saved.split('-');
        return new Date(parseInt(p[0], 10), parseInt(p[1], 10) - 1, 1);
      }
      return firstOfMonth(new Date());
    }
    let displayMonth = loadDisplayMonth();
    let currentView = localStorage.getItem(VIEW_KEY) || 'calendar';
    let lastEvents = [];
    function monthLabel(d) {
      return d.toLocaleString(undefined, { month: 'long', year: 'numeric' });
    }
    function updateMonthLabel() {
      document.getElementById('month-label').textContent = monthLabel(displayMonth);
    }
    function calPillLabel(item) {
      if (item.kind === 'episode' && item.season_number != null && item.episode_number != null) {
        return item.title + ' S' + item.season_number + 'E' + item.episode_number;
      }
      return item.title;
    }
    function renderMonthGrid(events) {
      const root = document.getElementById('calendar');
      const byDate = itemsByDate(events);
      const y = displayMonth.getFullYear();
      const m = displayMonth.getMonth();
      const startPad = new Date(y, m, 1).getDay();
      const daysInMonth = new Date(y, m + 1, 0).getDate();
      const todayStr = ymd(new Date());
      const dows = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];
      let html = '<div class="cal-grid">';
      dows.forEach(function (label) { html += '<div class="cal-dow">' + label + '</div>'; });
      const totalCells = Math.ceil((startPad + daysInMonth) / 7) * 7;
      for (let i = 0; i < totalCells; i++) {
        const dayNum = i - startPad + 1;
        let cellDate;
        let outside = false;
        if (dayNum < 1) {
          const prev = new Date(y, m, dayNum);
          cellDate = prev;
          outside = true;
        } else if (dayNum > daysInMonth) {
          const next = new Date(y, m + 1, dayNum - daysInMonth);
          cellDate = next;
          outside = true;
        } else {
          cellDate = new Date(y, m, dayNum);
        }
        const key = ymd(cellDate);
        const items = byDate[key] || [];
        const today = !outside && key === todayStr;
        html += '<div class="cal-cell' + (outside ? ' outside' : '') + (today ? ' today' : '') + '">';
        html += '<div class="cal-day-num">' + cellDate.getDate() + '</div>';
        const shown = items.slice(0, MAX_PILLS);
        shown.forEach(function (item) {
          const app = arrApp(item);
          const label = esc(calPillLabel(item));
          const st = item.status || 'missing';
          const inner = arrIconSVG(app) + '<span class="cal-pill-text">' + label + '</span><span class="st-dot st-' + esc(st) + '" title="' + label + '"></span>';
          const cls = 'cal-pill app-' + esc(app);
          if (item.arr_url) {
            html += '<a class="' + cls + '" href="' + esc(item.arr_url) + '" target="_blank" rel="noopener noreferrer" title="' + label + '">' + inner + '</a>';
          } else {
            html += '<span class="' + cls + '" title="' + label + '">' + inner + '</span>';
          }
        });
        if (items.length > MAX_PILLS) {
          html += '<div class="cal-more">+' + (items.length - MAX_PILLS) + ' more</div>';
        }
        html += '</div>';
      }
      html += '</div>';
      root.innerHTML = html;
    }
    function renderList(events) {
      const root = document.getElementById('calendar');
      if (!events.length) {
        root.innerHTML = '<p class="empty">No upcoming items in this range. Check plugin settings and enabled instances.</p>';
        return;
      }
      root.innerHTML = events.map(function (day) {
        const cards = (day.items || []).map(function (item) { return renderCard(item, false); }).join('');
        return '<section class="day"><h2>' + esc(day.date) + '</h2>' + cards + '</section>';
      }).join('');
    }
    function renderView(mode) {
      if (mode === 'list') renderList(lastEvents);
      else renderMonthGrid(lastEvents);
    }
    function applyViewChrome(mode) {
      currentView = mode;
      document.querySelector('.wrap').classList.toggle('calendar-active', mode === 'calendar');
      document.getElementById('view-calendar').classList.toggle('active', mode === 'calendar');
      document.getElementById('view-list').classList.toggle('active', mode === 'list');
      updateMonthLabel();
    }
    function setView(mode, skipLoad) {
      localStorage.setItem(VIEW_KEY, mode);
      applyViewChrome(mode);
      if (skipLoad) {
        renderView(mode);
        return;
      }
      loadData();
    }
    function monthQueryRange() {
      const y = displayMonth.getFullYear();
      const m = displayMonth.getMonth();
      const start = y + '-' + pad2(m + 1) + '-01';
      const end = y + '-' + pad2(m + 1) + '-' + pad2(new Date(y, m + 1, 0).getDate());
      return { start: start, end: end };
    }
    async function loadData() {
      const status = document.getElementById('status');
      const errBox = document.getElementById('errors');
      let url = 'api/calendar';
      if (currentView === 'calendar') {
        const r = monthQueryRange();
        url += '?start=' + encodeURIComponent(r.start) + '&end=' + encodeURIComponent(r.end);
      }
      status.textContent = 'Loading…';
      try {
        const res = await fetch(url, { credentials: 'same-origin' });
        const data = await res.json();
        if (!res.ok) {
          status.textContent = data.error || 'Request failed';
          return;
        }
        status.textContent = '';
        errBox.innerHTML = '';
        if (data.errors && data.errors.length) {
          errBox.innerHTML = data.errors.map(function (e) {
            return '<div class="err"><strong>' + esc(e.source) + '</strong>: ' + esc(e.message) + '</div>';
          }).join('');
        }
        lastEvents = filterEvents(data.events || []);
        renderView(currentView);
        if (currentView === 'calendar' && !lastEvents.length) {
          document.getElementById('calendar').innerHTML = '<p class="empty">Nothing airing this month in Sonarr or Radarr.</p>';
        }
      } catch (err) {
        status.textContent = 'Failed to load calendar.';
        console.error(err);
      }
    }
    function shiftMonth(delta) {
      displayMonth = new Date(displayMonth.getFullYear(), displayMonth.getMonth() + delta, 1);
      localStorage.setItem(MONTH_KEY, displayMonth.getFullYear() + '-' + pad2(displayMonth.getMonth() + 1));
      updateMonthLabel();
      if (currentView === 'calendar') loadData();
    }
    (function initLegend() {
      var son = document.getElementById('legend-sonarr-icon');
      var rad = document.getElementById('legend-radarr-icon');
      if (son) son.innerHTML = arrIconSVG('sonarr') + ' Sonarr (TV)';
      if (rad) rad.innerHTML = arrIconSVG('radarr') + ' Radarr (Movies)';
    })();
    function setTab(name) {
      document.querySelectorAll('.tabs button').forEach(function (b) {
        b.classList.toggle('active', b.getAttribute('data-tab') === name);
      });
      document.getElementById('toolbar-calendar').style.display = name === 'calendar' ? '' : 'none';
      const cal = document.getElementById('calendar');
      if (name === 'calendar') {
        loadData();
        return;
      }
      const urls = { downloads: 'api/queue', wanted: 'api/wanted', health: 'api/health', prowlarr: 'api/prowlarr', digest: 'api/digest' };
      const url = urls[name];
      cal.innerHTML = '<p class="empty">Loading…</p>';
      fetch(url, { credentials: 'same-origin' }).then(function (res) { return res.json(); }).then(function (data) {
        if (name === 'health') {
          cal.innerHTML = (data.reports || []).map(function (r) {
            const cls = r.ok ? 'health-ok' : 'health-bad';
            const issues = (r.issues || []).map(function (i) { return '<li>' + esc(i.message || i.type) + '</li>'; }).join('');
            return '<section class="day"><h2 class="' + cls + '">' + esc(r.source) + '</h2>' +
              (r.error ? '<div class="err">' + esc(r.error) + '</div>' : '') +
              (issues ? '<ul>' + issues + '</ul>' : '<p class="empty">No issues</p>') + '</section>';
          }).join('') || '<p class="empty">No health data</p>';
          return;
        }
        if (name === 'downloads') {
          cal.innerHTML = (data.records || []).map(function (r) {
            return '<article class="card"><div><div class="title">' + esc(r.title) + '</div><div class="meta">' +
              esc(r.source || '') + ' · ' + esc(r.status || '') + ' · ' + Math.round(r.size ? ((r.size - (r.sizeleft||0))/r.size)*100 : 0) + '%</div></div></article>';
          }).join('') || '<p class="empty">Queue is empty</p>';
          return;
        }
        if (name === 'wanted') {
          cal.innerHTML = (data.items || []).map(function (it) {
            return '<article class="card"><div class="title">' + esc(it.series_title || it.title) + '</div><div class="meta">' +
              esc(it.source || '') + '</div></article>';
          }).join('') || '<p class="empty">Nothing missing</p>';
          return;
        }
        if (name === 'prowlarr') {
          cal.innerHTML = '<pre class="meta">' + esc(JSON.stringify(data, null, 2)) + '</pre>';
          return;
        }
        if (name === 'digest') {
          const today = (data.today || []).map(function (it) { return renderCard(it, false); }).join('');
          const week = (data.this_week || []).map(function (it) { return renderCard(it, true); }).join('');
          cal.innerHTML = '<section class="day"><h2>Today</h2>' + (today || '<p class="empty">Nothing today</p>') + '</section>' +
            '<section class="day"><h2>This week</h2>' + (week || '<p class="empty">Nothing this week</p>') + '</section>';
        }
      }).catch(function () { cal.innerHTML = '<p class="empty">Failed to load</p>'; });
    }
    document.querySelectorAll('.tabs button').forEach(function (btn) {
      btn.addEventListener('click', function () { setTab(btn.getAttribute('data-tab')); });
    });
    document.querySelectorAll('#filter-bar button').forEach(function (btn) {
      btn.addEventListener('click', function () {
        const f = btn.getAttribute('data-filter');
        const v = btn.getAttribute('data-value');
        if (f === 'kind') {
          filters.kind = v;
          document.querySelectorAll('#filter-bar button[data-filter="kind"]').forEach(function (b) {
            b.classList.toggle('active', b === btn);
          });
        } else {
          filters.status = filters.status === v ? null : v;
          document.querySelectorAll('#filter-bar button[data-filter="status"]').forEach(function (b) {
            b.classList.toggle('active', b === btn && filters.status === v);
          });
        }
        renderView(currentView);
      });
    });
    document.getElementById('view-calendar').addEventListener('click', function () { setView('calendar'); });
    document.getElementById('view-list').addEventListener('click', function () { setView('list'); });
    document.getElementById('month-prev').addEventListener('click', function () { shiftMonth(-1); });
    document.getElementById('month-next').addEventListener('click', function () { shiftMonth(1); });
    applyViewChrome(currentView);
    loadData();
  </script>
</body>
</html>`
}