package pipeline

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/text-augment/augment/internal/utils"
	"github.com/text-augment/augment/pkg/config"
	"github.com/text-augment/augment/pkg/deduplicator"
	"github.com/text-augment/augment/pkg/io"
	"github.com/text-augment/augment/pkg/strategies"
	"github.com/text-augment/augment/pkg/validator"
)

type AugmentPipeline struct {
	config          *config.Config
	validator       *validator.Validator
	deduplicator    *deduplicator.Deduplicator
	strategies      []strategies.AugmentStrategy
	strategyChain   *strategies.StrategyChain
	tfidf           *strategies.TFIDFCalculator
	checkpoint      *Checkpoint
	stats           *Stats
	dryRun          bool
	dryRunResults   []DryRunResult
	dryRunLimit     int
}

type DryRunResult struct {
	Original  string
	Augmented []string
}

type Checkpoint struct {
	LastProcessed int64  `json:"last_processed"`
	OutputPath    string `json:"output_path"`
	Timestamp     int64  `json:"timestamp"`
}

type Stats struct {
	OriginalCount      int64
	AugmentedCount     int64
	ValidCount         int64
	DuplicateCount     int64
	HardSamples        []string
	StrategyStats      map[string]int64
	SimilarityScores   []float64
	OriginalLabels     map[string]int64
	AugmentedLabels    map[string]int64
	AugmentedTexts     []string
	mu                 sync.Mutex
}

func (s *Stats) GetAugmentedTexts() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	texts := make([]string, len(s.AugmentedTexts))
	copy(texts, s.AugmentedTexts)
	return texts
}

type AugmentResult struct {
	Original   *io.DataItem
	Augmented  *io.DataItem
	Strategy   string
	Similarity float64
	Valid      bool
	Duplicate  bool
}

func NewAugmentPipeline(cfg *config.Config) *AugmentPipeline {
	tfidf := strategies.NewTFIDFCalculator()
	
	pipeline := &AugmentPipeline{
		config:       cfg,
		validator:    validator.NewValidator(&cfg.Validation),
		deduplicator: deduplicator.NewDeduplicator(&cfg.Deduplication),
		tfidf:        tfidf,
		stats: &Stats{
			StrategyStats:    make(map[string]int64),
			SimilarityScores: []float64{},
			OriginalLabels:   make(map[string]int64),
			AugmentedLabels:  make(map[string]int64),
			AugmentedTexts:   []string{},
			HardSamples:      []string{},
		},
		dryRun:      false,
		dryRunLimit: 10,
	}

	for _, stratCfg := range cfg.Augment.Strategies {
		if strat, ok := strategies.GetStrategy(stratCfg.Name, tfidf); ok {
			strat.SetParams(stratCfg.Parameters)
			pipeline.strategies = append(pipeline.strategies, strat)
		}
	}

	if len(cfg.Augment.StrategyChain) > 0 {
		chain, err := strategies.NewStrategyChain(cfg.Augment.StrategyChain, tfidf)
		if err == nil {
			pipeline.strategyChain = chain
		}
	}

	return pipeline
}

func (p *AugmentPipeline) SetDryRun(enable bool) {
	p.dryRun = enable
}

func (p *AugmentPipeline) GetDryRunResults() []DryRunResult {
	return p.dryRunResults
}

func (p *AugmentPipeline) LoadCheckpoint() error {
	if !p.config.Checkpoint.Enable {
		return nil
	}

	data, err := os.ReadFile(p.config.Checkpoint.Path)
	if err != nil {
		if os.IsNotExist(err) {
			p.checkpoint = &Checkpoint{}
			return nil
		}
		return err
	}

	var cp Checkpoint
	if err := json.Unmarshal(data, &cp); err != nil {
		return err
	}

	p.checkpoint = &cp
	return nil
}

func (p *AugmentPipeline) SaveCheckpoint(current int64) error {
	if !p.config.Checkpoint.Enable {
		return nil
	}

	p.checkpoint = &Checkpoint{
		LastProcessed: current,
		OutputPath:    p.config.Output.Path,
		Timestamp:     time.Now().Unix(),
	}

	data, err := json.MarshalIndent(p.checkpoint, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(p.config.Checkpoint.Path, data, 0644)
}

func (p *AugmentPipeline) Run() (*Stats, error) {
	if err := p.LoadCheckpoint(); err != nil {
		return nil, err
	}

	reader, err := io.NewStreamReader(
		p.config.Input.Path,
		p.config.Input.Format,
		p.config.Input.TextCol,
		p.config.Input.LabelCol,
		p.config.Input.HasHeader,
	)
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	var writer *io.StreamWriter
	if !p.dryRun {
		writer, err = io.NewStreamWriter(
			p.config.Output.Path,
			p.config.Output.Format,
			p.config.Input.TextCol,
			p.config.Input.LabelCol,
		)
		if err != nil {
			return nil, err
		}
		defer writer.Close()
	}

	items := []*io.DataItem{}
	for {
		item, err := reader.Read()
		if err != nil {
			break
		}
		if item != nil && item.Text != "" {
			items = append(items, item)
		}
	}

	for _, item := range items {
		p.tfidf.AddDocument(item.Text)
		p.stats.mu.Lock()
		if item.Label != "" {
			p.stats.OriginalLabels[item.Label]++
		}
		p.stats.mu.Unlock()
	}

	fmt.Printf("Total samples to process: %d\n", len(items))

	if p.config.Augment.EnableExactCount {
		fmt.Printf("Target augments per sample: %d (exact count mode)\n", p.config.Augment.TargetAugments)
	}

	jobs := make(chan *io.DataItem, len(items))
	results := make(chan *AugmentResult, len(items)*p.config.Augment.TargetAugments*2)

	var wg sync.WaitGroup

	for i := 0; i < p.config.Parallel.NumWorkers; i++ {
		wg.Add(1)
		go p.worker(jobs, results, &wg)
	}

	go func() {
		for _, item := range items {
			jobs <- item
		}
		close(jobs)
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	for result := range results {
		atomic.AddInt64(&p.stats.AugmentedCount, 1)
		
		if result.Duplicate {
			atomic.AddInt64(&p.stats.DuplicateCount, 1)
			continue
		}
		
		if result.Valid {
			atomic.AddInt64(&p.stats.ValidCount, 1)
			
			if !p.dryRun && writer != nil {
				writer.Write(result.Augmented)
			}
			
			p.stats.mu.Lock()
			p.stats.StrategyStats[result.Strategy]++
			p.stats.SimilarityScores = append(p.stats.SimilarityScores, result.Similarity)
			p.stats.AugmentedTexts = append(p.stats.AugmentedTexts, result.Augmented.Text)
			if result.Augmented.Label != "" {
				p.stats.AugmentedLabels[result.Augmented.Label]++
			}
			p.stats.mu.Unlock()
		}

		if result.Valid && p.dryRun && len(p.dryRunResults) < p.dryRunLimit {
			p.addDryRunResult(result)
		}
	}

	p.stats.OriginalCount = int64(len(items))
	
	fmt.Println("Processing completed!")
	
	return p.stats, nil
}

func (p *AugmentPipeline) addDryRunResult(result *AugmentResult) {
	p.stats.mu.Lock()
	defer p.stats.mu.Unlock()
	
	for i := range p.dryRunResults {
		if p.dryRunResults[i].Original == result.Original.Text {
			p.dryRunResults[i].Augmented = append(p.dryRunResults[i].Augmented, result.Augmented.Text)
			return
		}
	}
	
	if len(p.dryRunResults) < p.dryRunLimit {
		p.dryRunResults = append(p.dryRunResults, DryRunResult{
			Original:  result.Original.Text,
			Augmented: []string{result.Augmented.Text},
		})
	}
}

func (p *AugmentPipeline) worker(jobs <-chan *io.DataItem, results chan<- *AugmentResult, wg *sync.WaitGroup) {
	defer wg.Done()

	for item := range jobs {
		p.processItem(item, results)
	}
}

func (p *AugmentPipeline) processItem(item *io.DataItem, results chan<- *AugmentResult) {
	p.deduplicator.SetOriginal(item.Text)
	
	targetCount := p.config.Augment.NumAugments
	if p.config.Augment.EnableExactCount {
		targetCount = p.config.Augment.TargetAugments
	}
	
	maxAttempts := targetCount * p.config.Augment.MaxAttempts
	validCount := 0
	attempts := 0
	
	for validCount < targetCount && attempts < maxAttempts {
		attempts++
		
		var strat strategies.AugmentStrategy
		var augmentedText string
		var err error
		
		if p.config.Augment.StrategyMode == "chain" && p.strategyChain != nil {
			strat = p.strategyChain
			augmentedText, err = strat.Augment(item.Text, p.config.Augment.Language)
		} else {
			strat = p.selectStrategy()
			augmentedText, err = strat.Augment(item.Text, p.config.Augment.Language)
		}
		
		if err != nil || augmentedText == "" {
			continue
		}
		
		if p.deduplicator.IsDuplicate(augmentedText) {
			results <- &AugmentResult{
				Original:  item,
				Augmented: &io.DataItem{Text: augmentedText, Label: item.Label},
				Strategy:  strat.Name(),
				Valid:     false,
				Duplicate: true,
			}
			continue
		}
		
		validation := p.validator.Validate(item.Text, augmentedText)
		
		if !validation.Valid {
			continue
		}
		
		validCount++
		
		results <- &AugmentResult{
			Original:   item,
			Augmented: &io.DataItem{
				Text:     augmentedText,
				Label:    item.Label,
			},
			Strategy:   strat.Name(),
			Similarity: validation.Similarity,
			Valid:      validation.Valid,
			Duplicate:  false,
		}
	}
	
	if p.config.Augment.EnableExactCount && validCount < targetCount {
		p.stats.mu.Lock()
		p.stats.HardSamples = append(p.stats.HardSamples, item.Text)
		p.stats.mu.Unlock()
	}
}

func (p *AugmentPipeline) selectStrategy() strategies.AugmentStrategy {
	if len(p.strategies) == 0 {
		return nil
	}

	totalWeight := 0.0
	for _, stratCfg := range p.config.Augment.Strategies {
		totalWeight += stratCfg.Weight
	}

	r := utils.RandomFloat() * totalWeight
	cumulative := 0.0

	for i, stratCfg := range p.config.Augment.Strategies {
		cumulative += stratCfg.Weight
		if r <= cumulative {
			return p.strategies[i]
		}
	}

	return p.strategies[0]
}

func (s *Stats) GetStats() map[string]interface{} {
	return map[string]interface{}{
		"original_count":   s.OriginalCount,
		"augmented_count":  s.AugmentedCount,
		"valid_count":      s.ValidCount,
		"duplicate_count":  s.DuplicateCount,
		"valid_rate":       float64(s.ValidCount) / float64(s.AugmentedCount),
		"strategy_stats":   s.StrategyStats,
		"original_labels":  s.OriginalLabels,
		"augmented_labels": s.AugmentedLabels,
		"hard_samples":     len(s.HardSamples),
	}
}

func (s *Stats) Print() {
	fmt.Println("\n=== Augmentation Statistics ===")
	fmt.Printf("Original samples: %d\n", s.OriginalCount)
	fmt.Printf("Augmented attempts: %d\n", s.AugmentedCount)
	fmt.Printf("Valid samples: %d\n", s.ValidCount)
	fmt.Printf("Duplicate samples filtered: %d\n", s.DuplicateCount)
	if s.AugmentedCount > 0 {
		fmt.Printf("Valid rate: %.2f%%\n", float64(s.ValidCount)/float64(s.AugmentedCount)*100)
	}
	if len(s.HardSamples) > 0 {
		fmt.Printf("Hard samples (failed to reach target): %d\n", len(s.HardSamples))
	}
	fmt.Println("\nStrategy distribution:")
	for strat, count := range s.StrategyStats {
		fmt.Printf("  %s: %d\n", strat, count)
	}
	fmt.Println("================================")
}

func (s *Stats) PrintHardSamples(limit int) {
	if len(s.HardSamples) == 0 {
		return
	}
	
	fmt.Printf("\n=== Hard Samples (first %d) ===\n", min(limit, len(s.HardSamples)))
	for i, sample := range s.HardSamples {
		if i >= limit {
			break
		}
		fmt.Printf("%d. %s\n", i+1, sample)
	}
	fmt.Println("================================")
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
