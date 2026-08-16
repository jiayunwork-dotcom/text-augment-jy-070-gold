package reporter

import (
	"fmt"
	"html/template"
	"math"
	"os"
	"sort"

	"github.com/text-augment/augment/pkg/pipeline"
)

type ReportGenerator struct {
	stats *pipeline.Stats
	texts []string
}

func NewReportGenerator(stats *pipeline.Stats) *ReportGenerator {
	return &ReportGenerator{stats: stats, texts: []string{}}
}

func (r *ReportGenerator) SetTexts(texts []string) {
	r.texts = texts
}

type ReportData struct {
	Title            string
	OriginalCount    int64
	AugmentedCount   int64
	ValidCount       int64
	ValidRate        string
	StrategyData     []StrategyItem
	SimilarityData   []HistogramItem
	Distinct1        string
	Distinct2        string
	LabelComparison  []LabelCompareItem
}

type StrategyItem struct {
	Name  string
	Count int64
	Ratio string
}

type HistogramItem struct {
	Range string
	Count int
}

type LabelCompareItem struct {
	Label       string
	Original    int64
	Augmented   int64
	OriginalPct string
	AugmentedPct string
}

func (r *ReportGenerator) CalculateDistinctN(texts []string, n int) float64 {
	if len(texts) == 0 {
		return 0.0
	}

	ngrams := make(map[string]bool)
	totalNgrams := 0

	for _, text := range texts {
		runes := []rune(text)
		if len(runes) < n {
			continue
		}
		for i := 0; i <= len(runes)-n; i++ {
			ngram := string(runes[i : i+n])
			ngrams[ngram] = true
			totalNgrams++
		}
	}

	if totalNgrams == 0 {
		return 0.0
	}

	return float64(len(ngrams)) / float64(totalNgrams)
}

func (r *ReportGenerator) GenerateHistogram(scores []float64, bins int) []HistogramItem {
	if len(scores) == 0 {
		return []HistogramItem{}
	}

	histogram := make([]HistogramItem, bins)
	binSize := 1.0 / float64(bins)

	for i := 0; i < bins; i++ {
		start := float64(i) * binSize
		end := start + binSize
		histogram[i] = HistogramItem{
			Range: fmt.Sprintf("%.2f-%.2f", start, end),
			Count: 0,
		}
	}

	for _, score := range scores {
		if score < 0 {
			score = 0
		}
		if score >= 1.0 {
			score = 0.99
		}
		binIdx := int(math.Floor(score / binSize))
		if binIdx >= 0 && binIdx < bins {
			histogram[binIdx].Count++
		}
	}

	return histogram
}

func (r *ReportGenerator) GenerateHTML(outputPath string) error {
	strategyData := []StrategyItem{}
	for name, count := range r.stats.StrategyStats {
		ratio := 0.0
		if r.stats.ValidCount > 0 {
			ratio = float64(count) / float64(r.stats.ValidCount) * 100
		}
		strategyData = append(strategyData, StrategyItem{
			Name:  name,
			Count: count,
			Ratio: fmt.Sprintf("%.2f%%", ratio),
		})
	}

	sort.Slice(strategyData, func(i, j int) bool {
		return strategyData[i].Count > strategyData[j].Count
	})

	validRate := "0.00%"
	if r.stats.AugmentedCount > 0 {
		validRate = fmt.Sprintf("%.2f%%", float64(r.stats.ValidCount)/float64(r.stats.AugmentedCount)*100)
	}

	histogram := r.GenerateHistogram(r.stats.SimilarityScores, 10)

	labelComparison := []LabelCompareItem{}
	allLabels := make(map[string]bool)
	for label := range r.stats.OriginalLabels {
		allLabels[label] = true
	}
	for label := range r.stats.AugmentedLabels {
		allLabels[label] = true
	}

	for label := range allLabels {
		origCount := r.stats.OriginalLabels[label]
		augCount := r.stats.AugmentedLabels[label]
		
		origPct := 0.0
		if r.stats.OriginalCount > 0 {
			origPct = float64(origCount) / float64(r.stats.OriginalCount) * 100
		}
		
		augPct := 0.0
		if r.stats.ValidCount > 0 {
			augPct = float64(augCount) / float64(r.stats.ValidCount) * 100
		}

		labelComparison = append(labelComparison, LabelCompareItem{
			Label:       label,
			Original:    origCount,
			Augmented:   augCount,
			OriginalPct: fmt.Sprintf("%.2f%%", origPct),
			AugmentedPct: fmt.Sprintf("%.2f%%", augPct),
		})
	}

	distinct1 := r.CalculateDistinctN(r.texts, 1)
	distinct2 := r.CalculateDistinctN(r.texts, 2)

	data := ReportData{
		Title:           "Text Augmentation Report",
		OriginalCount:   r.stats.OriginalCount,
		AugmentedCount:  r.stats.AugmentedCount,
		ValidCount:      r.stats.ValidCount,
		ValidRate:       validRate,
		StrategyData:    strategyData,
		SimilarityData:  histogram,
		Distinct1:       fmt.Sprintf("%.4f", distinct1),
		Distinct2:       fmt.Sprintf("%.4f", distinct2),
		LabelComparison: labelComparison,
	}

	htmlTemplate := `
<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{.Title}}</title>
    <script src="https://cdn.jsdelivr.net/npm/chart.js"></script>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; background: #f5f5f5; padding: 20px; }
        .container { max-width: 1200px; margin: 0 auto; }
        .header { background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); color: white; padding: 30px; border-radius: 10px; margin-bottom: 30px; }
        .header h1 { font-size: 28px; margin-bottom: 10px; }
        .stats-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 20px; margin-bottom: 30px; }
        .stat-card { background: white; padding: 20px; border-radius: 10px; box-shadow: 0 2px 10px rgba(0,0,0,0.1); }
        .stat-card .label { color: #666; font-size: 14px; margin-bottom: 5px; }
        .stat-card .value { font-size: 32px; font-weight: bold; color: #333; }
        .section { background: white; padding: 25px; border-radius: 10px; box-shadow: 0 2px 10px rgba(0,0,0,0.1); margin-bottom: 25px; }
        .section h2 { font-size: 20px; margin-bottom: 20px; color: #333; border-bottom: 2px solid #667eea; padding-bottom: 10px; }
        .chart-container { height: 300px; margin-bottom: 20px; }
        table { width: 100%; border-collapse: collapse; }
        th, td { padding: 12px; text-align: left; border-bottom: 1px solid #eee; }
        th { background: #f8f9fa; font-weight: 600; color: #555; }
        tr:hover { background: #f8f9fa; }
        .bar { display: inline-block; height: 8px; background: #667eea; border-radius: 4px; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>📊 文本增强统计报告</h1>
            <p>Text Augmentation Quality Statistics</p>
        </div>

        <div class="stats-grid">
            <div class="stat-card">
                <div class="label">原始样本数</div>
                <div class="value">{{.OriginalCount}}</div>
            </div>
            <div class="stat-card">
                <div class="label">增强生成数</div>
                <div class="value">{{.AugmentedCount}}</div>
            </div>
            <div class="stat-card">
                <div class="label">有效样本数</div>
                <div class="value">{{.ValidCount}}</div>
            </div>
            <div class="stat-card">
                <div class="label">有效增强率</div>
                <div class="value">{{.ValidRate}}</div>
            </div>
        </div>

        <div class="section">
            <h2>🎯 各策略样本分布</h2>
            <div class="chart-container">
                <canvas id="strategyChart"></canvas>
            </div>
            <table>
                <thead>
                    <tr><th>策略名称</th><th>样本数</th><th>占比</th></tr>
                </thead>
                <tbody>
                    {{range .StrategyData}}
                    <tr><td>{{.Name}}</td><td>{{.Count}}</td><td>{{.Ratio}}</td></tr>
                    {{end}}
                </tbody>
            </table>
        </div>

        <div class="section">
            <h2>📈 语义相似度分布</h2>
            <div class="chart-container">
                <canvas id="similarityChart"></canvas>
            </div>
        </div>

        <div class="section">
            <h2>🔢 多样性指标</h2>
            <div class="stats-grid">
                <div class="stat-card">
                    <div class="label">Distinct-1</div>
                    <div class="value">{{.Distinct1}}</div>
                </div>
                <div class="stat-card">
                    <div class="label">Distinct-2</div>
                    <div class="value">{{.Distinct2}}</div>
                </div>
            </div>
        </div>

        <div class="section">
            <h2>🏷️ 标签分布对比</h2>
            <div class="chart-container">
                <canvas id="labelChart"></canvas>
            </div>
            <table>
                <thead>
                    <tr><th>标签</th><th>原始数量</th><th>原始占比</th><th>增强数量</th><th>增强占比</th></tr>
                </thead>
                <tbody>
                    {{range .LabelComparison}}
                    <tr>
                        <td>{{.Label}}</td>
                        <td>{{.Original}}</td>
                        <td>{{.OriginalPct}}</td>
                        <td>{{.Augmented}}</td>
                        <td>{{.AugmentedPct}}</td>
                    </tr>
                    {{end}}
                </tbody>
            </table>
        </div>
    </div>

    <script>
        var strategyLabels = [{{range .StrategyData}}"{{.Name}}",{{end}}];
        var strategyData = [{{range .StrategyData}}{{.Count}},{{end}}];
        
        var similarityLabels = [{{range .SimilarityData}}"{{.Range}}",{{end}}];
        var similarityData = [{{range .SimilarityData}}{{.Count}},{{end}}];
        
        var labelLabels = [{{range .LabelComparison}}"{{.Label}}",{{end}}];
        var labelOriginal = [{{range .LabelComparison}}{{.Original}},{{end}}];
        var labelAugmented = [{{range .LabelComparison}}{{.Augmented}},{{end}}];

        new Chart(document.getElementById('strategyChart'), {
            type: 'pie',
            data: {
                labels: strategyLabels,
                datasets: [{
                    data: strategyData,
                    backgroundColor: ['#FF6384', '#36A2EB', '#FFCE56', '#4BC0C0', '#9966FF', '#FF9F40']
                }]
            },
            options: { responsive: true, maintainAspectRatio: false }
        });

        new Chart(document.getElementById('similarityChart'), {
            type: 'bar',
            data: {
                labels: similarityLabels,
                datasets: [{
                    label: '样本数',
                    data: similarityData,
                    backgroundColor: 'rgba(102, 126, 234, 0.8)'
                }]
            },
            options: { responsive: true, maintainAspectRatio: false, scales: { y: { beginAtZero: true } } }
        });

        new Chart(document.getElementById('labelChart'), {
            type: 'bar',
            data: {
                labels: labelLabels,
                datasets: [
                    { label: '原始', data: labelOriginal, backgroundColor: '#36A2EB' },
                    { label: '增强', data: labelAugmented, backgroundColor: '#FF6384' }
                ]
            },
            options: { responsive: true, maintainAspectRatio: false, scales: { y: { beginAtZero: true } } }
        });
    </script>
</body>
</html>`

	tmpl, err := template.New("report").Parse(htmlTemplate)
	if err != nil {
		return err
	}

	file, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer file.Close()

	return tmpl.Execute(file, data)
}
