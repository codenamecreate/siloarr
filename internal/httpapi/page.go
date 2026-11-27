package httpapi

func calendarPageHTML() string {
	return `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>Arr Calendar</title>
  <style>
    :root { color-scheme: dark light; font-family: system-ui, sans-serif; }
    body { margin: 0; padding: 1.25rem; background: #0f1115; color: #e8eaed; }
  .wrap { max-width: 52rem; margin: 0 auto; }
    h1 { font-size: 1.35rem; font-weight: 600; margin: 0 0 .25rem; }
    .sub { color: #9aa0a6; font-size: .875rem; margin-bottom: 1.25rem; }
    .err { background: #3b1214; border: 1px solid #8b3a3f; color: #f5c2c7; padding: .75rem 1rem; border-radius: .5rem; margin-bottom: 1rem; font-size: .875rem; }
    .day { margin-bottom: 1.5rem; }
    .day h2 { font-size: .95rem; color: #bdc1c6; margin: 0 0 .5rem; font-weight: 600; }
    .card { display: flex; gap: .75rem; padding: .65rem .75rem; background: #1a1d23; border-radius: .5rem; margin-bottom: .5rem; align-items: flex-start; }
    .card img { width: 2.5rem; height: 3.75rem; object-fit: cover; border-radius: .25rem; background: #2a2f38; flex-shrink: 0; }
    .title { font-weight: 600; font-size: .9rem; }
    .meta { font-size: .8rem; color: #9aa0a6; margin-top: .15rem; }
    .badge { display: inline-block; font-size: .7rem; padding: .1rem .35rem; border-radius: .25rem; background: #2d333b; margin-right: .35rem; }
    .empty { color: #9aa0a6; font-size: .9rem; }
    #status { font-size: .8rem; color: #9aa0a6; margin-bottom: .75rem; }
  </style>
</head>
<body>
  <div class="wrap">
    <h1>Arr Calendar</h1>
    <p class="sub">Upcoming episodes and movies from your Sonarr and Radarr instances.</p>
    <div id="status">Loading…</div>
    <div id="errors"></div>
    <div id="calendar"></div>
  </div>
  <script>
    function esc(s) {
      return String(s).replace(/[&<>"']/g, function (c) {
        return ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]);
      });
    }
    function meta(item) {
      const parts = [];
      if (item.kind === 'episode') {
        if (item.season_number != null && item.episode_number != null) {
          parts.push('S' + item.season_number + 'E' + item.episode_number);
        }
        if (item.episode_title) parts.push(item.episode_title);
      }
      parts.push(item.source);
      if (item.has_file) parts.push('on disk');
      else if (item.monitored) parts.push('monitored');
      return parts.join(' · ');
    }
    async function load() {
      const status = document.getElementById('status');
      const root = document.getElementById('calendar');
      const errBox = document.getElementById('errors');
      try {
        const res = await fetch('api/calendar', { credentials: 'same-origin' });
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
        const events = data.events || [];
        if (!events.length) {
          root.innerHTML = '<p class="empty">No upcoming items in this range. Check plugin settings and enabled instances.</p>';
          return;
        }
        root.innerHTML = events.map(function (day) {
          const cards = (day.items || []).map(function (item) {
            const img = item.poster_url
              ? '<img src="' + esc(item.poster_url) + '" alt="" loading="lazy" />'
              : '<img alt="" />';
            return '<article class="card">' + img +
              '<div><div class="title">' + esc(item.title) + '</div>' +
              '<div class="meta"><span class="badge">' + esc(item.kind) + '</span>' + esc(meta(item)) + '</div></div></article>';
          }).join('');
          return '<section class="day"><h2>' + esc(day.date) + '</h2>' + cards + '</section>';
        }).join('');
      } catch (err) {
        status.textContent = 'Failed to load calendar.';
        console.error(err);
      }
    }
    load();
  </script>
</body>
</html>`
}