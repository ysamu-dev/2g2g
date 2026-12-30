package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"html/template"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type metricValue struct {
	NsOp   float64 `json:"ns_op"`
	Bytes  float64 `json:"bytes"`
	Allocs float64 `json:"allocs"`
}

type benchEntry struct {
	Name      string                 `json:"name"`
	FullName  string                 `json:"full_name"`
	IsMassive bool                   `json:"is_massive"`
	Values    map[string]metricValue `json:"values"`
}

type reportPayload struct {
	Versions []string     `json:"versions"`
	Metrics  []benchEntry `json:"metrics"`
}

var (
	benchRe     = regexp.MustCompile(`^(Benchmark\S+)\s+(\d+)\s+([\d.]+)\s+ns/op(?:\s+([\d.]+)\s+B/op)?(?:\s+([\d.]+)\s+allocs/op)?`)
	cpuSuffixRe = regexp.MustCompile(`-\d+$`)
)

func parseFile(path string) (string, map[string]metricValue, []string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", nil, nil, err
	}
	defer func() {
		_ = f.Close()
	}()

	sums := make(map[string]metricValue)
	counts := make(map[string]int)
	var order []string

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		m := benchRe.FindStringSubmatch(strings.TrimSpace(scanner.Text()))
		if m == nil {
			continue
		}
		name := cpuSuffixRe.ReplaceAllString(m[1], "")
		ns, _ := strconv.ParseFloat(m[3], 64)
		bytes, _ := strconv.ParseFloat(m[4], 64)
		allocs, _ := strconv.ParseFloat(m[5], 64)

		if _, ok := sums[name]; !ok {
			order = append(order, name)
		}
		cur := sums[name]
		cur.NsOp += ns
		cur.Bytes += bytes
		cur.Allocs += allocs
		sums[name] = cur
		counts[name]++
	}

	for _, name := range order {
		c := float64(counts[name])
		cur := sums[name]
		cur.NsOp /= c
		cur.Bytes /= c
		cur.Allocs /= c
		sums[name] = cur
	}

	label := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	return label, sums, order, scanner.Err()
}

func formatDuration(ns float64) string {
	switch {
	case ns >= 1e9:
		return fmt.Sprintf("%.2f s", ns/1e9)
	case ns >= 1e6:
		return fmt.Sprintf("%.2f ms", ns/1e6)
	case ns >= 1e3:
		return fmt.Sprintf("%.2f µs", ns/1e3)
	default:
		return fmt.Sprintf("%.0f ns", ns)
	}
}

func formatBytes(b float64) string {
	switch {
	case b >= 1024*1024:
		return fmt.Sprintf("%.2f Mo", b/(1024*1024))
	case b >= 1024:
		return fmt.Sprintf("%.2f Ko", b/1024)
	default:
		return fmt.Sprintf("%.0f o", b)
	}
}

func formatDelta(oldVal, newVal float64) string {
	if oldVal == 0 {
		return "—"
	}
	pct := ((newVal - oldVal) / oldVal) * 100
	if math.Abs(pct) < 1.0 {
		return "~0.0%"
	}
	if pct <= -1.0 {
		return fmt.Sprintf("🟢 **%.1f%%**", pct)
	}
	return fmt.Sprintf("🔴 +%.1f%%", pct)
}

var exitFunc = os.Exit

func writeHTMLReport(outPath string, payload reportPayload) error {
	return writeHTMLReportWithTemplate(outPath, htmlReportTemplate, payload)
}

func writeHTMLReportWithTemplate(outPath, tmplStr string, payload reportPayload) (err error) {
	f, err := os.Create(outPath)
	if err != nil {
		return err
	}
	return writeReportToCloser(f, tmplStr, payload)
}

func writeReportToCloser(w io.WriteCloser, tmplStr string, payload reportPayload) (err error) {
	defer func() {
		if closeErr := w.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}()

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	tmpl, err := template.New("report").Parse(tmplStr)
	if err != nil {
		return err
	}

	return tmpl.Execute(w, string(jsonData))
}

func printMarkdown(w io.Writer, versions []string, entries []benchEntry) {
	n := len(versions)
	if n == 1 {
		v := versions[0]
		_, _ = fmt.Fprintf(w, "## 📊 Résultats des benchmarks (`%s`)\n\n", v)
		_, _ = fmt.Fprintln(w, "| Benchmark | Temps | Mémoire | Allocations |")
		_, _ = fmt.Fprintln(w, "| :--- | :---: | :---: | :---: |")
		for _, e := range entries {
			val := e.Values[v]
			_, _ = fmt.Fprintf(w, "| **`%s`** | %s | %s | %.0f allocs/op |\n",
				e.Name, formatDuration(val.NsOp), formatBytes(val.Bytes), val.Allocs)
		}
		return
	}

	if n == 2 {
		oldV, newV := versions[0], versions[1]
		_, _ = fmt.Fprintf(w, "## ⚡ Gains de performance (`%s` → `%s`)\n\n", oldV, newV)
		_, _ = fmt.Fprintf(w, "| Benchmark | Temps (`%s`) | Temps (`%s`) | Gain Temps | Mémoire (`%s`) | Mémoire (`%s`) | Gain RAM |\n",
			oldV, newV, oldV, newV)
		_, _ = fmt.Fprintln(w, "| :--- | :---: | :---: | :---: | :---: | :---: | :---: |")

		for _, e := range entries {
			cur, hasNew := e.Values[newV]
			prev, hasOld := e.Values[oldV]
			if !hasNew {
				continue
			}
			if hasOld {
				_, _ = fmt.Fprintf(w, "| **`%s`** | %s | %s | %s | %s | %s | %s |\n",
					e.Name,
					formatDuration(prev.NsOp), formatDuration(cur.NsOp), formatDelta(prev.NsOp, cur.NsOp),
					formatBytes(prev.Bytes), formatBytes(cur.Bytes), formatDelta(prev.Bytes, cur.Bytes),
				)
			} else {
				_, _ = fmt.Fprintf(w, "| **`%s`** | — | %s | *Nouveau* | — | %s | *Nouveau* |\n",
					e.Name, formatDuration(cur.NsOp), formatBytes(cur.Bytes))
			}
		}
		return
	}

	firstV, lastV := versions[0], versions[n-1]
	_, _ = fmt.Fprintf(w, "## 📈 Évolution des performances (%s)\n\n", strings.Join(versions, " → "))
	var headers, aligns []string
	headers = append(headers, "Benchmark")
	aligns = append(aligns, ":---")
	for _, v := range versions {
		headers = append(headers, fmt.Sprintf("Temps (`%s`)", v))
		aligns = append(aligns, ":---:")
	}
	headers = append(headers, fmt.Sprintf("Gain Temps (`%s`→`%s`)", firstV, lastV), fmt.Sprintf("Gain RAM (`%s`→`%s`)", firstV, lastV))
	aligns = append(aligns, ":---:", ":---:")

	_, _ = fmt.Fprintln(w, "| "+strings.Join(headers, " | ")+" |")
	_, _ = fmt.Fprintln(w, "| "+strings.Join(aligns, " | ")+" |")

	for _, e := range entries {
		var row []string
		row = append(row, fmt.Sprintf("**`%s`**", e.Name))
		for _, v := range versions {
			if val, ok := e.Values[v]; ok {
				row = append(row, formatDuration(val.NsOp))
			} else {
				row = append(row, "—")
			}
		}
		vFirst, okFirst := e.Values[firstV]
		vLast, okLast := e.Values[lastV]
		if okFirst && okLast {
			row = append(row, formatDelta(vFirst.NsOp, vLast.NsOp), formatDelta(vFirst.Bytes, vLast.Bytes))
		} else {
			row = append(row, "*N/A*", "*N/A*")
		}
		_, _ = fmt.Fprintln(w, "| "+strings.Join(row, " | ")+" |")
	}
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("benchmd", flag.ContinueOnError)
	fs.SetOutput(stderr)
	htmlOut := fs.String("html", "", "Chemin optionnel pour générer un rapport graphique HTML")
	if err := fs.Parse(args); err != nil {
		return 1
	}

	if fs.NArg() < 1 {
		_, _ = fmt.Fprintln(stderr, "Usage: go run ./scripts/benchmd [-html report.html] <v1.txt> [v2.txt ... vN.txt]")
		return 1
	}

	var versions []string
	allMetrics := make(map[string]*benchEntry)
	var globalOrder []string
	seenOrder := make(map[string]bool)

	for _, path := range fs.Args() {
		label, metrics, order, err := parseFile(path)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "Erreur lecture %s: %v\n", path, err)
			return 1
		}
		versions = append(versions, label)

		for _, fullName := range order {
			if !seenOrder[fullName] {
				seenOrder[fullName] = true
				globalOrder = append(globalOrder, fullName)
				shortName := strings.TrimPrefix(fullName, "Benchmark")
				allMetrics[fullName] = &benchEntry{
					Name:      shortName,
					FullName:  fullName,
					IsMassive: strings.Contains(fullName, "Massive"),
					Values:    make(map[string]metricValue),
				}
			}
			allMetrics[fullName].Values[label] = metrics[fullName]
		}
	}

	sort.SliceStable(globalOrder, func(i, j int) bool {
		return !allMetrics[globalOrder[i]].IsMassive && allMetrics[globalOrder[j]].IsMassive
	})

	var entries []benchEntry
	for _, fullName := range globalOrder {
		entries = append(entries, *allMetrics[fullName])
	}

	printMarkdown(stdout, versions, entries)

	if *htmlOut != "" {
		payload := reportPayload{
			Versions: versions,
			Metrics:  entries,
		}
		if err := writeHTMLReport(*htmlOut, payload); err != nil {
			_, _ = fmt.Fprintf(stderr, "Erreur génération HTML: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintf(stderr, "✅ Rapport HTML généré : %s\n", *htmlOut)
	}

	return 0
}

func main() {
	exitFunc(run(os.Args[1:], os.Stdout, os.Stderr))
}

const htmlReportTemplate = `<!DOCTYPE html>
<html lang="fr">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>2g2g — Rapport Benchmarks</title>
  <script src="https://cdn.jsdelivr.net/npm/chart.js@4.6.4/dist/chart.umd.min.js"></script>
  <style>
    :root {
      --bg: #0b1120;
      --surface: #1e293b;
      --surface-hover: #273549;
      --border: #334155;
      --text: #f8fafc;
      --muted: #94a3b8;
      --accent: #38bdf8;
      --green: #10b981;
      --red: #f43f5e;
    }
    * { box-sizing: border-box; }
    body {
      font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
      background: var(--bg);
      color: var(--text);
      margin: 0;
      padding: 2rem 1.5rem;
      line-height: 1.5;
    }
    .container { max-width: 1280px; margin: 0 auto; }
    header {
      display: flex;
      flex-wrap: wrap;
      justify-content: space-between;
      align-items: flex-end;
      gap: 1rem;
      margin-bottom: 2rem;
      border-bottom: 1px solid var(--border);
      padding-bottom: 1.25rem;
    }
    h1 { font-size: 1.85rem; color: var(--accent); margin: 0 0 0.25rem 0; }
    p.sub { color: var(--muted); margin: 0; font-size: 0.95rem; }

    /* Controls */
    .controls {
      display: flex;
      flex-wrap: wrap;
      gap: 0.75rem;
      align-items: center;
      background: var(--surface);
      padding: 0.75rem 1rem;
      border-radius: 10px;
      border: 1px solid var(--border);
    }
    .controls label { font-size: 0.85rem; color: var(--muted); }
    select, input[type="text"], button {
      background: var(--bg);
      color: var(--text);
      border: 1px solid var(--border);
      border-radius: 6px;
      padding: 0.45rem 0.75rem;
      font-size: 0.875rem;
      outline: none;
    }
    select:focus, input[type="text"]:focus { border-color: var(--accent); }
    .tabs { display: flex; gap: 0.5rem; margin-bottom: 1.5rem; }
    .tab-btn {
      background: var(--surface);
      border: 1px solid var(--border);
      color: var(--muted);
      padding: 0.6rem 1.1rem;
      border-radius: 8px;
      cursor: pointer;
      font-weight: 600;
      transition: all 0.15s;
    }
    .tab-btn.active {
      background: var(--accent);
      color: #0b1120;
      border-color: var(--accent);
    }

    /* KPI Grid */
    .kpi-grid {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
      gap: 1rem;
      margin-bottom: 1.75rem;
    }
    .kpi-card {
      background: var(--surface);
      border: 1px solid var(--border);
      border-radius: 12px;
      padding: 1.15rem 1.25rem;
    }
    .kpi-title { font-size: 0.8rem; text-transform: uppercase; letter-spacing: 0.05em; color: var(--muted); }
    .kpi-value { font-size: 1.65rem; font-weight: 700; margin: 0.25rem 0; }
    .kpi-sub { font-size: 0.8rem; color: var(--muted); }

    /* Charts */
    .charts-grid {
      display: grid;
      grid-template-columns: 1fr;
      gap: 1.5rem;
      margin-bottom: 2rem;
    }
    .card {
      background: var(--surface);
      border: 1px solid var(--border);
      border-radius: 12px;
      padding: 1.5rem;
      box-shadow: 0 4px 12px rgba(0,0,0,0.25);
    }
    .card-header {
      display: flex;
      justify-content: space-between;
      align-items: center;
      margin-bottom: 1rem;
    }
    h2 { font-size: 1.05rem; color: #e2e8f0; margin: 0; }
    canvas { max-height: 360px; }

    /* Table */
    .table-wrapper { overflow-x: auto; }
    table { width: 100%; border-collapse: collapse; font-size: 0.875rem; }
    th, td { padding: 0.75rem 0.9rem; text-align: right; border-bottom: 1px solid var(--border); }
    th:first-child, td:first-child { text-align: left; }
    th { background: rgba(15, 23, 42, 0.6); color: var(--muted); font-weight: 600; position: sticky; top: 0; }
    tr:hover td { background: var(--surface-hover); }
    .bench-name { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-weight: 600; color: #e2e8f0; }
    .badge {
      display: inline-block;
      padding: 0.15rem 0.5rem;
      border-radius: 999px;
      font-size: 0.78rem;
      font-weight: 600;
    }
    .badge-good { background: rgba(16, 185, 129, 0.15); color: var(--green); }
    .badge-bad { background: rgba(244, 63, 94, 0.15); color: var(--red); }
    .badge-neutral { background: rgba(148, 163, 184, 0.15); color: var(--muted); }
  </style>
</head>
<body>
  <div class="container">
    <header>
      <div>
        <h1>🚀 2g2g — Rapport de Benchmarks</h1>
        <p class="sub" id="subtitle"></p>
      </div>
      <div class="controls" id="compareControls">
        <label for="baseSelect">Référence :</label>
        <select id="baseSelect"></select>
        <label for="targetSelect">Cible :</label>
        <select id="targetSelect"></select>
        <label style="display:flex;align-items:center;gap:0.35rem;cursor:pointer;">
          <input type="checkbox" id="logScaleToggle"> Échelle Log
        </label>
      </div>
    </header>

    <div class="tabs" id="categoryTabs">
      <button class="tab-btn active" data-cat="fast">⚡ Benchmarks Rapides</button>
      <button class="tab-btn" data-cat="massive">🐘 Benchmarks Massifs</button>
      <button class="tab-btn" data-cat="all">📊 Tous</button>
    </div>

    <div class="kpi-grid" id="kpiGrid"></div>

    <div class="charts-grid">
      <div class="card">
        <div class="card-header"><h2>⏱️ Temps d'exécution (plus bas = meilleur)</h2></div>
        <canvas id="timeChart"></canvas>
      </div>
      <div class="card">
        <div class="card-header"><h2>🧠 Mémoire allouée (plus bas = meilleur)</h2></div>
        <canvas id="memChart"></canvas>
      </div>
      <div class="card">
        <div class="card-header"><h2>📦 Allocations mémoire — allocs / op (plus bas = meilleur)</h2></div>
        <canvas id="allocChart"></canvas>
      </div>
    </div>

    <div class="card">
      <div class="card-header">
        <h2>📋 Détail complet des métriques</h2>
        <input type="text" id="searchInput" placeholder="Filtrer un benchmark...">
      </div>
      <div class="table-wrapper">
        <table id="metricsTable"></table>
      </div>
    </div>
  </div>

  <textarea id="bench-data" style="display:none;" readonly>{{.}}</textarea>
  <script>
    const payload = JSON.parse(document.getElementById('bench-data').textContent);
    const versions = payload.versions;
    const palette = ['#64748b', '#8b5cf6', '#f59e0b', '#10b981', '#38bdf8', '#ec4899'];

    let activeCategory = 'fast';
    let searchQuery = '';
    let baseVer = versions[0];
    let targetVer = versions[versions.length - 1];
    let charts = {};

    document.getElementById('subtitle').textContent = versions.length > 1
      ? 'Comparaison multi-versions : ' + versions.join(' → ')
      : 'Analyse de la version : ' + versions[0];

    const hasMassive = payload.metrics.some(m => m.is_massive);
    const hasFast = payload.metrics.some(m => !m.is_massive);
    if (!hasMassive || !hasFast) {
      document.getElementById('categoryTabs').style.display = 'none';
      activeCategory = 'all';
    }

    const baseSelect = document.getElementById('baseSelect');
    const targetSelect = document.getElementById('targetSelect');
    if (versions.length <= 1) {
      baseSelect.style.display = 'none';
      targetSelect.style.display = 'none';
      document.querySelectorAll('label[for="baseSelect"], label[for="targetSelect"]').forEach(el => el.style.display = 'none');
    } else {
      versions.forEach((v, idx) => {
        baseSelect.add(new Option(v, v, idx === 0, idx === 0));
        targetSelect.add(new Option(v, v, idx === versions.length - 1, idx === versions.length - 1));
      });
      baseSelect.addEventListener('change', () => { baseVer = baseSelect.value; renderAll(); });
      targetSelect.addEventListener('change', () => { targetVer = targetSelect.value; renderAll(); });
    }

    document.getElementById('logScaleToggle').addEventListener('change', renderAll);
    document.getElementById('searchInput').addEventListener('input', (e) => {
      searchQuery = e.target.value.toLowerCase();
      renderTable();
    });

    document.querySelectorAll('.tab-btn').forEach(btn => {
      btn.addEventListener('click', () => {
        document.querySelectorAll('.tab-btn').forEach(b => b.classList.remove('active'));
        btn.classList.add('active');
        activeCategory = btn.dataset.cat;
        renderAll();
      });
    });

    function fmtDuration(ns) {
      if (ns == null) return '—';
      if (ns >= 1e9) return (ns / 1e9).toFixed(2) + ' s';
      if (ns >= 1e6) return (ns / 1e6).toFixed(2) + ' ms';
      if (ns >= 1e3) return (ns / 1e3).toFixed(2) + ' µs';
      return Math.round(ns) + ' ns';
    }

    function fmtBytes(b) {
      if (b == null) return '—';
      if (b >= 1024 * 1024) return (b / (1024 * 1024)).toFixed(2) + ' Mo';
      if (b >= 1024) return (b / 1024).toFixed(2) + ' Ko';
      return Math.round(b) + ' o';
    }

    function deltaBadge(oldVal, newVal) {
      if (!oldVal || !newVal) return '<span class="badge badge-neutral">—</span>';
      const pct = ((newVal - oldVal) / oldVal) * 100;
      if (Math.abs(pct) < 1.0) return '<span class="badge badge-neutral">~0.0%</span>';
      if (pct <= -1.0) return '<span class="badge badge-good">' + pct.toFixed(1) + '%</span>';
      return '<span class="badge badge-bad">+' + pct.toFixed(1) + '%</span>';
    }

    function getFilteredMetrics() {
      return payload.metrics.filter(m => {
        if (activeCategory === 'fast' && m.is_massive) return false;
        if (activeCategory === 'massive' && !m.is_massive) return false;
        return true;
      });
    }

    function renderKPIs(items) {
      const grid = document.getElementById('kpiGrid');
      if (versions.length <= 1 || baseVer === targetVer) {
        grid.innerHTML = '<div class="kpi-card"><div class="kpi-title">Benchmarks analysés</div><div class="kpi-value">' + items.length + '</div><div class="kpi-sub">Version ' + targetVer + '</div></div>';
        return;
      }

      const timeDeltas = [], memDeltas = [], allocDeltas = [];
      items.forEach(m => {
        const b = m.values[baseVer], t = m.values[targetVer];
        if (b && t && b.ns_op > 0) timeDeltas.push(((t.ns_op - b.ns_op) / b.ns_op) * 100);
        if (b && t && b.bytes > 0) memDeltas.push(((t.bytes - b.bytes) / b.bytes) * 100);
        if (b && t && b.allocs > 0) allocDeltas.push(((t.allocs - b.allocs) / b.allocs) * 100);
      });

      const median = arr => {
        if (!arr.length) return 0;
        const s = [...arr].sort((a, b) => a - b);
        const mid = Math.floor(s.length / 2);
        return s.length % 2 ? s[mid] : (s[mid - 1] + s[mid]) / 2;
      };

      const renderCard = (title, val) => {
        const color = val <= -1 ? 'var(--green)' : (val >= 1 ? 'var(--red)' : 'var(--text)');
        const sign = val > 0 ? '+' : '';
        return '<div class="kpi-card">' +
          '<div class="kpi-title">' + title + '</div>' +
          '<div class="kpi-value" style="color:' + color + '">' + sign + val.toFixed(1) + '%</div>' +
          '<div class="kpi-sub">Médiane (' + baseVer + ' → ' + targetVer + ')</div>' +
        '</div>';
      };

      grid.innerHTML =
        renderCard('⏱️ Évolution Temps', median(timeDeltas)) +
        renderCard('🧠 Évolution Mémoire', median(memDeltas)) +
        renderCard('📦 Évolution Allocations', median(allocDeltas)) +
        '<div class="kpi-card"><div class="kpi-title">Benchmarks comparés</div><div class="kpi-value">' + items.length + '</div><div class="kpi-sub">Catégorie active</div></div>';
    }

    function renderBarChart(canvasId, items, extractFn, unitFormatter) {
      if (typeof Chart === 'undefined') return;
      if (charts[canvasId]) charts[canvasId].destroy();
      const useLog = document.getElementById('logScaleToggle').checked;
      const labels = items.map(m => m.name);

      const datasets = versions.map((v, idx) => {
        const isLast = idx === versions.length - 1;
        return {
          label: v,
          data: items.map(m => m.values[v] ? extractFn(m.values[v]) : null),
          backgroundColor: isLast ? '#38bdf8' : palette[idx % (palette.length - 1)],
          borderRadius: 5
        };
      });

      charts[canvasId] = new Chart(document.getElementById(canvasId), {
        type: 'bar',
        data: { labels, datasets },
        options: {
          responsive: true,
          interaction: { mode: 'index', intersect: false },
          plugins: {
            legend: { labels: { color: '#f8fafc' } },
            tooltip: {
              callbacks: {
                label: ctx => ctx.dataset.label + ' : ' + unitFormatter(ctx.raw)
              }
            }
          },
          scales: {
            x: { ticks: { color: '#94a3b8', maxRotation: 35 }, grid: { color: '#1e293b' } },
            y: {
              type: useLog ? 'logarithmic' : 'linear',
              ticks: {
                color: '#94a3b8',
                callback: v => unitFormatter(v)
              },
              grid: { color: '#334155' },
              beginAtZero: !useLog
            }
          }
        }
      });
    }

    function renderTable() {
      const items = getFilteredMetrics().filter(m => m.name.toLowerCase().includes(searchQuery));
      const table = document.getElementById('metricsTable');
      const isCompare = versions.length > 1 && baseVer !== targetVer;

      let thead = '<thead><tr><th>Benchmark</th>';
      versions.forEach(v => {
        thead += '<th>Temps (' + v + ')</th><th>RAM (' + v + ')</th><th>Allocs (' + v + ')</th>';
      });
      if (isCompare) {
        thead += '<th>Δ Temps (' + baseVer + '→' + targetVer + ')</th><th>Δ RAM</th><th>Δ Allocs</th>';
      }
      thead += '</tr></thead>';

      let tbody = '<tbody>';
      items.forEach(m => {
        tbody += '<tr><td class="bench-name">' + m.name + '</td>';
        versions.forEach(v => {
          const val = m.values[v];
          tbody += '<td>' + (val ? fmtDuration(val.ns_op) : '—') + '</td>' +
                   '<td>' + (val ? fmtBytes(val.bytes) : '—') + '</td>' +
                   '<td>' + (val ? Math.round(val.allocs).toLocaleString('fr-FR') : '—') + '</td>';
        });
        if (isCompare) {
          const b = m.values[baseVer], t = m.values[targetVer];
          tbody += '<td>' + deltaBadge(b?.ns_op, t?.ns_op) + '</td>' +
                   '<td>' + deltaBadge(b?.bytes, t?.bytes) + '</td>' +
                   '<td>' + deltaBadge(b?.allocs, t?.allocs) + '</td>';
        }
        tbody += '</tr>';
      });
      tbody += '</tbody>';

      table.innerHTML = thead + tbody;
    }

    function renderAll() {
      const items = getFilteredMetrics();
      renderKPIs(items);
      renderBarChart('timeChart', items, v => v.ns_op, fmtDuration);
      renderBarChart('memChart', items, v => v.bytes, fmtBytes);
      renderBarChart('allocChart', items, v => Math.round(v.allocs), v => v != null ? Math.round(v).toLocaleString('fr-FR') + ' allocs' : '—');
      renderTable();
    }

    renderAll();
  </script>
</body>
</html>`
