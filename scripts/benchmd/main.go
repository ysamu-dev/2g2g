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
	NsOp     float64 `json:"ns_op"`
	Bytes    float64 `json:"bytes"`
	Allocs   float64 `json:"allocs"`
	MBPerSec float64 `json:"mb_per_sec"`
	RowsSec  float64 `json:"rows_sec"`
	RSSMB    float64 `json:"rss_mb"`
	DiskMB   float64 `json:"disk_mb"`
	CPUPct   float64 `json:"cpu_pct"`
	Status   string  `json:"status,omitempty"`
}

type benchEntry struct {
	Name      string                 `json:"name"`
	FullName  string                 `json:"full_name"`
	IsMassive bool                   `json:"is_massive"`
	IsMicro   bool                   `json:"is_micro"`
	Values    map[string]metricValue `json:"values"`
}

type reportPayload struct {
	Versions []string     `json:"versions"`
	Metrics  []benchEntry `json:"metrics"`
}

var (
	benchPrefixRe = regexp.MustCompile(`^(Benchmark\S+)\s+(\d+)\s+(.+)$`)
	cpuSuffixRe   = regexp.MustCompile(`-\d+$`)
)

func parseBenchLine(line string) (string, metricValue, bool) {
	m := benchPrefixRe.FindStringSubmatch(strings.TrimSpace(line))
	if m == nil {
		return "", metricValue{}, false
	}

	name := cpuSuffixRe.ReplaceAllString(m[1], "")
	fields := strings.Fields(m[3])

	var val metricValue
	for i := 0; i+1 < len(fields); i += 2 {
		num, err := strconv.ParseFloat(fields[i], 64)
		if err != nil {
			continue
		}
		switch fields[i+1] {
		case "ns/op":
			val.NsOp = num
		case "B/op":
			val.Bytes = num
		case "allocs/op":
			val.Allocs = num
		case "MB/s":
			val.MBPerSec = num
		case "rows/s":
			val.RowsSec = num
		case "rss-MB":
			val.RSSMB = num
		case "disk-MB":
			val.DiskMB = num
		case "cpu-pct":
			val.CPUPct = num
		}
	}
	return name, val, val.NsOp > 0
}

func parseFile(path string) (string, map[string]metricValue, []string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", nil, nil, err
	}
	defer func() { _ = f.Close() }()

	sums := make(map[string]metricValue)
	counts := make(map[string]int)
	var order []string

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "BENCH_STATUS\t") {
			parts := strings.Split(line, "\t")
			if len(parts) >= 3 {
				name := cpuSuffixRe.ReplaceAllString(parts[1], "")
				if _, exists := sums[name]; !exists {
					order = append(order, name)
				}
				sums[name] = metricValue{Status: strings.TrimSpace(parts[2])}
				counts[name] = 1
			}
			continue
		}

		name, parsed, ok := parseBenchLine(line)
		if !ok {
			continue
		}
		if _, exists := sums[name]; !exists {
			order = append(order, name)
		}
		cur := sums[name]
		cur.NsOp += parsed.NsOp
		cur.Bytes += parsed.Bytes
		cur.Allocs += parsed.Allocs
		cur.MBPerSec += parsed.MBPerSec
		cur.RowsSec += parsed.RowsSec
		cur.RSSMB += parsed.RSSMB
		cur.DiskMB += parsed.DiskMB
		cur.CPUPct += parsed.CPUPct
		sums[name] = cur
		counts[name]++
	}

	for _, name := range order {
		c := float64(counts[name])
		cur := sums[name]
		if cur.Status == "" {
			cur.NsOp /= c
			cur.Bytes /= c
			cur.Allocs /= c
			cur.MBPerSec /= c
			cur.RowsSec /= c
			cur.RSSMB /= c
			cur.DiskMB /= c
			cur.CPUPct /= c
		}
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

func formatRate(r float64) string {
	switch {
	case r >= 1e6:
		return fmt.Sprintf("%.2f M/s", r/1e6)
	case r >= 1e3:
		return fmt.Sprintf("%.1f k/s", r/1e3)
	case r > 0:
		return fmt.Sprintf("%.0f /s", r)
	default:
		return "—"
	}
}

func formatDiskMB(mb float64) string {
	if mb <= 0.01 {
		return "0 Mo"
	}
	if mb >= 1024 {
		return fmt.Sprintf("%.2f Go", mb/1024)
	}
	return fmt.Sprintf("%.1f Mo", mb)
}

func formatCPUProfile(pct float64) string {
	if pct <= 0 {
		return "—"
	}
	switch {
	case pct < 75.0:
		return "💾 Limité Disque (I/O)"
	case pct <= 130.0:
		return "⚡ Mono-cœur optimal"
	default:
		return "🔥 Multi-cœur / GC actif"
	}
}

func formatCellDuration(v metricValue, ok bool) string {
	if !ok {
		return "—"
	}
	if v.Status == "OOM_LIMIT" {
		return "💥 Limite RAM"
	}
	if v.NsOp == 0 {
		return "—"
	}
	return formatDuration(v.NsOp)
}

func formatDelta(oldVal, newVal float64, higherIsBetter bool) string {
	if oldVal == 0 || newVal == 0 {
		return "—"
	}
	pct := ((newVal - oldVal) / oldVal) * 100
	if math.Abs(pct) < 1.0 {
		return "~0.0%"
	}
	isGood := (!higherIsBetter && pct <= -1.0) || (higherIsBetter && pct >= 1.0)
	sign := ""
	if pct > 0 {
		sign = "+"
	}
	if isGood {
		return fmt.Sprintf("🟢 **%s%.1f%%**", sign, pct)
	}
	return fmt.Sprintf("🔴 %s%.1f%%", sign, pct)
}

func effectiveRAMBytes(v metricValue) float64 {
	if v.RSSMB > 0 {
		return v.RSSMB * 1024 * 1024
	}
	return v.Bytes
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

func firstValidMetric(versions []string, values map[string]metricValue) (metricValue, bool) {
	for _, v := range versions {
		if val, ok := values[v]; ok && (val.NsOp > 0 || val.Status == "OOM_LIMIT") {
			return val, true
		}
	}
	return metricValue{}, false
}

func printMarkdown(w io.Writer, versions []string, entries []benchEntry) {
	n := len(versions)
	if n == 1 {
		v := versions[0]
		_, _ = fmt.Fprintf(w, "## 📊 Résultats des benchmarks (`%s`)\n\n", v)
		_, _ = fmt.Fprintln(w, "| Benchmark | Temps | Débit | RAM | Disque Temp. | Profil CPU |")
		_, _ = fmt.Fprintln(w, "| :--- | :---: | :---: | :---: | :---: | :---: |")
		for _, e := range entries {
			val, ok := e.Values[v]
			_, _ = fmt.Fprintf(w, "| **`%s`** | %s | %s | %s | %s | %s |\n",
				e.Name, formatCellDuration(val, ok), formatRate(val.RowsSec),
				formatBytes(effectiveRAMBytes(val)), formatDiskMB(val.DiskMB), formatCPUProfile(val.CPUPct))
		}
		return
	}

	if n == 2 {
		oldV, newV := versions[0], versions[1]
		_, _ = fmt.Fprintf(w, "## ⚡ Gains de performance (`%s` → `%s`)\n\n", oldV, newV)
		_, _ = fmt.Fprintf(w, "| Benchmark | Temps (`%s`) | Temps (`%s`) | Gain Temps | Débit (`%s` → `%s`) | Gain Débit | RAM (`%s` → `%s`) | Gain RAM | Disque (`%s`) | Profil CPU (`%s`) |\n",
			oldV, newV, oldV, newV, oldV, newV, newV, newV)
		_, _ = fmt.Fprintln(w, "| :--- | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: |")

		for _, e := range entries {
			cur, hasNew := e.Values[newV]
			prev, hasOld := e.Values[oldV]
			if !hasNew {
				continue
			}
			if hasOld && prev.Status == "OOM_LIMIT" && cur.NsOp > 0 {
				_, _ = fmt.Fprintf(w, "| **`%s`** | 💥 Limite RAM | %s | 🚀 **Débloqué en v2** | — → %s | 🚀 **Débloqué en v2** | 💥 → %s | 🚀 **Débloqué en v2** | %s | %s |\n",
					e.Name, formatDuration(cur.NsOp), formatRate(cur.RowsSec), formatBytes(effectiveRAMBytes(cur)),
					formatDiskMB(cur.DiskMB), formatCPUProfile(cur.CPUPct))
				continue
			}
			if hasOld && prev.NsOp > 0 {
				_, _ = fmt.Fprintf(w, "| **`%s`** | %s | %s | %s | %s → %s | %s | %s → %s | %s | %s | %s |\n",
					e.Name,
					formatDuration(prev.NsOp), formatDuration(cur.NsOp), formatDelta(prev.NsOp, cur.NsOp, false),
					formatRate(prev.RowsSec), formatRate(cur.RowsSec), formatDelta(prev.RowsSec, cur.RowsSec, true),
					formatBytes(effectiveRAMBytes(prev)), formatBytes(effectiveRAMBytes(cur)), formatDelta(effectiveRAMBytes(prev), effectiveRAMBytes(cur), false),
					formatDiskMB(cur.DiskMB), formatCPUProfile(cur.CPUPct),
				)
			} else {
				_, _ = fmt.Fprintf(w, "| **`%s`** | — | %s | *Nouveau* | — → %s | *Nouveau* | — → %s | *Nouveau* | %s | %s |\n",
					e.Name, formatDuration(cur.NsOp), formatRate(cur.RowsSec), formatBytes(effectiveRAMBytes(cur)),
					formatDiskMB(cur.DiskMB), formatCPUProfile(cur.CPUPct))
			}
		}
		return
	}

	lastV := versions[n-1]
	_, _ = fmt.Fprintf(w, "## 📈 Évolution des performances (%s)\n\n", strings.Join(versions, " → "))
	var headers, aligns []string
	headers = append(headers, "Benchmark")
	aligns = append(aligns, ":---")
	for _, v := range versions {
		headers = append(headers, fmt.Sprintf("Temps (`%s`)", v))
		aligns = append(aligns, ":---:")
	}
	headers = append(headers,
		fmt.Sprintf("Gain Temps (→`%s`)", lastV),
		fmt.Sprintf("Gain Débit (→`%s`)", lastV),
		fmt.Sprintf("Gain RAM (→`%s`)", lastV),
		fmt.Sprintf("Disque (`%s`)", lastV),
		fmt.Sprintf("Profil CPU (`%s`)", lastV),
	)
	aligns = append(aligns, ":---:", ":---:", ":---:", ":---:", ":---:")

	_, _ = fmt.Fprintln(w, "| "+strings.Join(headers, " | ")+" |")
	_, _ = fmt.Fprintln(w, "| "+strings.Join(aligns, " | ")+" |")

	for _, e := range entries {
		var row []string
		row = append(row, fmt.Sprintf("**`%s`**", e.Name))
		for _, v := range versions {
			val, ok := e.Values[v]
			row = append(row, formatCellDuration(val, ok))
		}
		vFirst, okFirst := firstValidMetric(versions[:n-1], e.Values)
		vLast, okLast := e.Values[lastV]
		if okFirst && okLast && vLast.NsOp > 0 {
			if vFirst.Status == "OOM_LIMIT" {
				row = append(row, "🚀 **Débloqué en v2**", "🚀 **Débloqué en v2**", "🚀 **Débloqué en v2**")
			} else {
				row = append(row,
					formatDelta(vFirst.NsOp, vLast.NsOp, false),
					formatDelta(vFirst.RowsSec, vLast.RowsSec, true),
					formatDelta(effectiveRAMBytes(vFirst), effectiveRAMBytes(vLast), false),
				)
			}
			row = append(row, formatDiskMB(vLast.DiskMB), formatCPUProfile(vLast.CPUPct))
		} else {
			row = append(row, "*N/A*", "*N/A*", "*N/A*", "—", "—")
		}
		_, _ = fmt.Fprintln(w, "| "+strings.Join(row, " | ")+" |")
	}
}

func isMicroBenchmark(name string) bool {
	return !strings.HasPrefix(name, "BenchmarkRelease_Matrix")
}

func isHeavyBenchmark(name string) bool {
	return strings.Contains(name, "Massive") ||
		strings.Contains(name, "/1M/") ||
		strings.Contains(name, "/4M/")
}

func benchCategoryRank(e *benchEntry) int {
	if e.IsMicro {
		return 2
	}
	if e.IsMassive {
		return 1
	}
	return 0
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("benchmd", flag.ContinueOnError)
	fs.SetOutput(stderr)
	htmlOut := fs.String("html", "", "Chemin optionnel pour générer un rapport graphique HTML")
	if err := fs.Parse(args); err != nil {
		return 1
	}

	if fs.NArg() < 1 {
		_, _ = fmt.Fprintln(stderr, "Usage: go run ./scripts/benchmd [-html report.html] <v1.0.txt> [v1.1.txt ... v2.0.txt]")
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
					IsMassive: isHeavyBenchmark(fullName),
					IsMicro:   isMicroBenchmark(fullName),
					Values:    make(map[string]metricValue),
				}
			}
			allMetrics[fullName].Values[label] = metrics[fullName]
		}
	}

	sort.SliceStable(globalOrder, func(i, j int) bool {
		return benchCategoryRank(allMetrics[globalOrder[i]]) < benchCategoryRank(allMetrics[globalOrder[j]])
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
      --amber: #f59e0b;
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
    .container { max-width: 1440px; margin: 0 auto; }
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
    .toolbar {
      display: flex;
      flex-wrap: wrap;
      justify-content: space-between;
      align-items: center;
      gap: 1rem;
      margin-bottom: 1.5rem;
    }
    .tabs { display: flex; flex-wrap: wrap; gap: 0.5rem; }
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

    .table-wrapper { overflow-x: auto; }
    table { width: 100%; border-collapse: collapse; font-size: 0.85rem; }
    th, td { padding: 0.7rem 0.8rem; text-align: right; border-bottom: 1px solid var(--border); white-space: nowrap; }
    th:first-child, td:first-child { text-align: left; }
    th { background: rgba(15, 23, 42, 0.6); color: var(--muted); font-weight: 600; position: sticky; top: 0; }
    tr:hover td { background: var(--surface-hover); }
    .bench-name { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-weight: 600; color: #e2e8f0; }
    .badge {
      display: inline-block;
      padding: 0.15rem 0.5rem;
      border-radius: 999px;
      font-size: 0.76rem;
      font-weight: 600;
    }
    .badge-good { background: rgba(16, 185, 129, 0.15); color: var(--green); }
    .badge-bad { background: rgba(244, 63, 94, 0.15); color: var(--red); }
    .badge-warn { background: rgba(245, 158, 11, 0.15); color: var(--amber); }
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

        <div class="toolbar" style="margin-bottom: 0.75rem;">
      <div class="tabs" id="categoryTabs">
        <button class="tab-btn active" data-cat="fast">⚡ CLI — Petits & Moyens (1k–100k)</button>
        <button class="tab-btn" data-cat="massive">🐘 CLI — Gros volumes & Stress (1M–4M)</button>
        <button class="tab-btn" data-cat="all_cli">📊 CLI — Tous</button>
      </div>
      <div class="controls" id="topoControlBox">
        <label for="topoSelect">Topologie :</label>
        <select id="topoSelect">
          <option value="all">Toutes topologies</option>
          <option value="ManySmallFiles">ManySmallFiles (milliers de petits)</option>
          <option value="FewLargeFiles">FewLargeFiles (quelques gros)</option>
        </select>
      </div>
    </div>
    <div class="tabs" style="margin-bottom: 1.5rem;">
      <button class="tab-btn" data-cat="micro">🔬 Micro-benchmarks internes (Engine & Store)</button>
    </div>

    <div class="kpi-grid" id="kpiGrid"></div>

    <div class="charts-grid">
      <div class="card">
        <div class="card-header"><h2 id="primaryChartTitle">🚀 Débit de traitement — lignes / sec (plus haut = meilleur)</h2></div>
        <canvas id="throughputChart"></canvas>
      </div>
      <div class="card">
        <div class="card-header"><h2>⏱️ Temps d'exécution (plus bas = meilleur)</h2></div>
        <canvas id="timeChart"></canvas>
      </div>
      <div class="card">
        <div class="card-header"><h2 id="memChartTitle">🧠 Pic mémoire RAM OS / Allouée (plus bas = meilleur)</h2></div>
        <canvas id="memChart"></canvas>
      </div>
      <div class="card" id="diskChartCard">
        <div class="card-header"><h2>💾 Pic espace disque temporaire — spillover MessagePack (Mo)</h2></div>
        <canvas id="diskChart"></canvas>
      </div>
    </div>

    <div class="card">
      <div class="card-header">
        <h2>📋 Détail complet des métriques</h2>
        <input type="text" id="searchInput" placeholder="Filtrer...">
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
    const palette = ['#64748b', '#8b5cf6', '#f59e0b', '#ec4899', '#10b981', '#38bdf8'];

    let activeCategory = 'fast';
    let activeTopology = 'all';
    let searchQuery = '';
    let baseVer = versions[0];
    let targetVer = versions[versions.length - 1];
    let charts = {};

    document.getElementById('subtitle').textContent = versions.length > 1
      ? 'Évolution multi-versions : ' + versions.join(' → ')
      : 'Analyse de la version : ' + versions[0];

    const hasFast = payload.metrics.some(m => !m.is_massive && !m.is_micro);
    const hasMassive = payload.metrics.some(m => m.is_massive && !m.is_micro);
    const hasAllCLI = hasFast || hasMassive;
    const hasMicro = payload.metrics.some(m => m.is_micro);

    document.querySelector('[data-cat="fast"]').style.display = hasFast ? '' : 'none';
    document.querySelector('[data-cat="massive"]').style.display = hasMassive ? '' : 'none';
    document.querySelector('[data-cat="all_cli"]').style.display = (hasFast && hasMassive) ? '' : 'none';
    document.querySelector('[data-cat="micro"]').style.display = hasMicro ? '' : 'none';

    if (!hasFast) {
      activeCategory = hasMassive ? 'massive' : 'micro';
      document.querySelectorAll('.tab-btn').forEach(b => b.classList.toggle('active', b.dataset.cat === activeCategory));
    }
    if (!hasAllCLI && !hasMicro) {
      document.getElementById('categoryTabs').style.display = 'none';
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

    document.getElementById('topoSelect').addEventListener('change', (e) => {
      activeTopology = e.target.value;
      renderAll();
    });
    document.getElementById('logScaleToggle').addEventListener('change', renderAll);
    document.getElementById('searchInput').addEventListener('input', (e) => {
      searchQuery = e.target.value.toLowerCase();
      renderAll();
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
      if (ns == null || ns === 0) return '—';
      if (ns >= 1e9) return (ns / 1e9).toFixed(2) + ' s';
      if (ns >= 1e6) return (ns / 1e6).toFixed(2) + ' ms';
      if (ns >= 1e3) return (ns / 1e3).toFixed(2) + ' µs';
      return Math.round(ns) + ' ns';
    }

    function fmtBytes(b) {
      if (b == null || b === 0) return '—';
      if (b >= 1024 * 1024) return (b / (1024 * 1024)).toFixed(2) + ' Mo';
      if (b >= 1024) return (b / 1024).toFixed(2) + ' Ko';
      return Math.round(b) + ' o';
    }

    function fmtRate(r) {
      if (r == null || r === 0) return '—';
      if (r >= 1e6) return (r / 1e6).toFixed(2) + ' M/s';
      if (r >= 1e3) return (r / 1e3).toFixed(1) + ' k/s';
      return Math.round(r) + ' /s';
    }

    function fmtAllocs(a) {
      if (a == null || a === 0) return '0 allocs';
      if (a >= 1e6) return (a / 1e6).toFixed(2) + ' M';
      if (a >= 1e3) return (a / 1e3).toFixed(1) + ' k';
      return Math.round(a) + ' allocs';
    }

    function fmtDiskMB(mb) {
      if (mb == null || mb <= 0.01) return '0 Mo';
      if (mb >= 1024) return (mb / 1024).toFixed(2) + ' Go';
      return mb.toFixed(1) + ' Mo';
    }

    function fmtCPUProfileBadge(pct) {
      if (!pct || pct <= 0) return '<span class="badge badge-neutral">—</span>';
      if (pct < 75) return '<span class="badge badge-warn">💾 Limité Disque (I/O)</span>';
      if (pct <= 130) return '<span class="badge badge-good">⚡ Mono-cœur optimal</span>';
      return '<span class="badge badge-neutral">🔥 Multi-cœur / GC actif</span>';
    }

    function getRamBytes(v) {
      if (!v) return 0;
      return v.rss_mb > 0 ? v.rss_mb * 1024 * 1024 : v.bytes;
    }

    function deltaBadge(oldVal, newVal, higherIsBetter = false) {
      if (!oldVal || !newVal) return '<span class="badge badge-neutral">—</span>';
      const pct = ((newVal - oldVal) / oldVal) * 100;
      if (Math.abs(pct) < 1.0) return '<span class="badge badge-neutral">~0.0%</span>';
      const isGood = (!higherIsBetter && pct <= -1.0) || (higherIsBetter && pct >= 1.0);
      const sign = pct > 0 ? '+' : '';
      return '<span class="badge ' + (isGood ? 'badge-good' : 'badge-bad') + '">' + sign + pct.toFixed(1) + '%</span>';
    }

    function getFilteredMetrics() {
      return payload.metrics.filter(m => {
        if (activeCategory === 'micro') {
          if (!m.is_micro) return false;
        } else {
          if (m.is_micro) return false;
          if (activeCategory === 'fast' && m.is_massive) return false;
          if (activeCategory === 'massive' && !m.is_massive) return false;
          if (activeTopology !== 'all' && !m.name.includes(activeTopology)) return false;
        }
        if (searchQuery && !m.name.toLowerCase().includes(searchQuery)) return false;
        return true;
      });
    }

    function renderKPIs(items, isMicroTab) {
      const grid = document.getElementById('kpiGrid');
      if (versions.length <= 1 || baseVer === targetVer) {
        grid.innerHTML = '<div class="kpi-card"><div class="kpi-title">Benchmarks analysés</div><div class="kpi-value">' + items.length + '</div><div class="kpi-sub">Version ' + targetVer + '</div></div>';
        return;
      }

      const timeDeltas = [], rateDeltas = [], memDeltas = [], allocDeltas = [];
      let unlockedCount = 0;
      items.forEach(m => {
        const b = m.values[baseVer], t = m.values[targetVer];
        if (b?.status === 'OOM_LIMIT' && t?.ns_op > 0) unlockedCount++;
        if (b && t && b.ns_op > 0 && t.ns_op > 0) timeDeltas.push(((t.ns_op - b.ns_op) / b.ns_op) * 100);
        if (b && t && b.rows_sec > 0 && t.rows_sec > 0) rateDeltas.push(((t.rows_sec - b.rows_sec) / b.rows_sec) * 100);
        if (b && t && b.allocs > 0 && t.allocs > 0) allocDeltas.push(((t.allocs - b.allocs) / b.allocs) * 100);
        const bRam = getRamBytes(b), tRam = getRamBytes(t);
        if (bRam > 0 && tRam > 0) memDeltas.push(((tRam - bRam) / bRam) * 100);
      });

      const median = arr => {
        if (!arr.length) return 0;
        const s = [...arr].sort((a, b) => a - b);
        const mid = Math.floor(s.length / 2);
        return s.length % 2 ? s[mid] : (s[mid - 1] + s[mid]) / 2;
      };

      const renderCard = (title, val, higherIsBetter = false) => {
        const isGood = (!higherIsBetter && val <= -1) || (higherIsBetter && val >= 1);
        const isBad = (!higherIsBetter && val >= 1) || (higherIsBetter && val <= -1);
        const color = isGood ? 'var(--green)' : (isBad ? 'var(--red)' : 'var(--text)');
        const sign = val > 0 ? '+' : '';
        return '<div class="kpi-card">' +
          '<div class="kpi-title">' + title + '</div>' +
          '<div class="kpi-value" style="color:' + color + '">' + sign + val.toFixed(1) + '%</div>' +
          '<div class="kpi-sub">Médiane (' + baseVer + ' → ' + targetVer + ')</div>' +
        '</div>';
      };

      if (isMicroTab) {
        grid.innerHTML =
          renderCard('⏱️ Évolution Latence (ns/op)', median(timeDeltas), false) +
          renderCard('🧠 Évolution Mémoire (B/op)', median(memDeltas), false) +
          renderCard('♻️ Évolution Allocs GC', median(allocDeltas), false);
      } else {
        grid.innerHTML =
          renderCard('🚀 Évolution Débit', median(rateDeltas), true) +
          renderCard('⏱️ Évolution Temps', median(timeDeltas), false) +
          renderCard('🧠 Évolution Mémoire (RSS)', median(memDeltas), false) +
          '<div class="kpi-card"><div class="kpi-title">Cas OOM débloqués</div><div class="kpi-value" style="color:var(--accent)">' + unlockedCount + '</div><div class="kpi-sub">Sur ' + items.length + ' scénarios</div></div>';
      }
    }

    function renderBarChart(canvasId, items, extractFn, unitFormatter) {
      if (typeof Chart === 'undefined') return;
      if (charts[canvasId]) charts[canvasId].destroy();
      const useLog = document.getElementById('logScaleToggle').checked;
      const labels = items.map(m => m.name.replace('Release_Matrix/', ''));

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
            x: { ticks: { color: '#94a3b8', maxRotation: 40 }, grid: { color: '#1e293b' } },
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

    function renderTable(items, isMicroTab) {
      const table = document.getElementById('metricsTable');
      const isCompare = versions.length > 1 && baseVer !== targetVer;

      let thead = '<thead><tr><th>Benchmark</th>';
      versions.forEach(v => {
        thead += '<th>Temps (' + v + ')</th>' +
                 '<th>' + (isMicroTab ? 'Allocs (' + v + ')' : 'Débit (' + v + ')') + '</th>' +
                 '<th>' + (isMicroTab ? 'Mémoire B/op (' + v + ')' : 'RAM (' + v + ')') + '</th>';
      });
      if (isCompare) {
        thead += '<th>' + (isMicroTab ? 'Δ Allocs' : 'Δ Débit') + ' (' + baseVer + '→' + targetVer + ')</th>' +
                 '<th>Δ Temps</th><th>Δ RAM</th>';
      }
      if (!isMicroTab) {
        thead += '<th>Disque (' + targetVer + ')</th><th>Profil CPU (' + targetVer + ')</th>';
      }
      thead += '</tr></thead>';

      let tbody = '<tbody>';
      items.forEach(m => {
        tbody += '<tr><td class="bench-name">' + m.name.replace('Release_Matrix/', '') + '</td>';
        versions.forEach(v => {
          const val = m.values[v];
          if (val?.status === 'OOM_LIMIT') {
            tbody += '<td><span class="badge badge-bad">💥 Limite RAM</span></td><td>—</td><td>💥</td>';
          } else {
            tbody += '<td>' + (val ? fmtDuration(val.ns_op) : '—') + '</td>' +
                     '<td>' + (val ? (isMicroTab ? fmtAllocs(val.allocs) : fmtRate(val.rows_sec)) : '—') + '</td>' +
                     '<td>' + (val ? fmtBytes(getRamBytes(val)) : '—') + '</td>';
          }
        });
        const t = m.values[targetVer];
        if (isCompare) {
          const b = m.values[baseVer];
          if (b?.status === 'OOM_LIMIT' && t?.ns_op > 0) {
            tbody += '<td><span class="badge badge-good">🚀 Débloqué en v2</span></td>' +
                     '<td><span class="badge badge-good">🚀 Débloqué en v2</span></td>' +
                     '<td><span class="badge badge-good">🚀 Débloqué en v2</span></td>';
          } else {
            const primaryDelta = isMicroTab
              ? deltaBadge(b?.allocs, t?.allocs, false)
              : deltaBadge(b?.rows_sec, t?.rows_sec, true);
            tbody += '<td>' + primaryDelta + '</td>' +
                     '<td>' + deltaBadge(b?.ns_op, t?.ns_op, false) + '</td>' +
                     '<td>' + deltaBadge(getRamBytes(b), getRamBytes(t), false) + '</td>';
          }
        }
        if (!isMicroTab) {
          tbody += '<td>' + (t ? fmtDiskMB(t.disk_mb) : '—') + '</td>' +
                   '<td>' + fmtCPUProfileBadge(t?.cpu_pct) + '</td>';
        }
        tbody += '</tr>';
      });
      tbody += '</tbody>';

      table.innerHTML = thead + tbody;
    }

    function renderAll() {
      const isMicroTab = activeCategory === 'micro';
      document.getElementById('topoControlBox').style.display = activeCategory === 'all_cli' ? '' : 'none';
      document.getElementById('diskChartCard').style.display = isMicroTab ? 'none' : '';
      document.getElementById('primaryChartTitle').textContent = isMicroTab
        ? '♻️ Allocations mémoire GC — allocs / op (plus bas = meilleur)'
        : '🚀 Débit de traitement — lignes / sec (plus haut = meilleur)';
      document.getElementById('memChartTitle').textContent = isMicroTab
        ? '🧠 Octets alloués par opération — B / op (plus bas = meilleur)'
        : '🧠 Pic mémoire RAM OS / Allouée (plus bas = meilleur)';

      const items = getFilteredMetrics();
      renderKPIs(items, isMicroTab);

      if (isMicroTab) {
        renderBarChart('throughputChart', items, v => v.allocs || 0, fmtAllocs);
      } else {
        renderBarChart('throughputChart', items, v => v.rows_sec || null, fmtRate);
      }
      renderBarChart('timeChart', items, v => v.ns_op || null, fmtDuration);
      renderBarChart('memChart', items, v => getRamBytes(v) || null, fmtBytes);
      if (!isMicroTab) {
        renderBarChart('diskChart', items, v => v.disk_mb || 0, fmtDiskMB);
      }
      renderTable(items, isMicroTab);
    }

    renderAll();
  </script>
</body>
</html>`
