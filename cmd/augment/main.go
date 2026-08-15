package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/text-augment/augment/pkg/config"
	"github.com/text-augment/augment/pkg/io"
	"github.com/text-augment/augment/pkg/pipeline"
	"github.com/text-augment/augment/pkg/reporter"
)

var (
	cfgFile        string
	inputPath      string
	outputPath     string
	numWorkers     int
	numAugments    int
	targetAugments int
	dryRun         bool
	exactCount     bool
)

var rootCmd = &cobra.Command{
	Use:   "augment",
	Short: "Text augmentation tool for NLP training",
	Long:  `A powerful text augmentation tool for NLP model training, supporting multiple strategies and both Chinese and English.`,
}

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Run text augmentation",
	Run:   runAugmentation,
}

var validateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Validate augmentation quality without output",
	Run:   runValidation,
}

var reportCmd = &cobra.Command{
	Use:   "report",
	Short: "Generate statistics report from output",
	Run:   generateReport,
}

var configInitCmd = &cobra.Command{
	Use:   "config-init",
	Short: "Generate default configuration file",
	Run:   generateConfig,
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&cfgFile, "config", "c", "config.yaml", "Configuration file path")
	
	runCmd.Flags().StringVarP(&inputPath, "input", "i", "", "Input file path")
	runCmd.Flags().StringVarP(&outputPath, "output", "o", "", "Output file path")
	runCmd.Flags().IntVarP(&numWorkers, "workers", "w", 4, "Number of worker processes")
	runCmd.Flags().IntVarP(&numAugments, "num", "n", 2, "Number of augmentations per sample")
	runCmd.Flags().IntVarP(&targetAugments, "target", "t", 2, "Target number of augmentations per sample (exact count)")
	runCmd.Flags().BoolVarP(&dryRun, "dry-run", "d", false, "Dry run mode - preview only, no output file")
	runCmd.Flags().BoolVarP(&exactCount, "exact", "e", false, "Enable exact count mode")

	validateCmd.Flags().StringVarP(&inputPath, "input", "i", "", "Input file path")
	validateCmd.Flags().IntVarP(&numWorkers, "workers", "w", 4, "Number of worker processes")
	validateCmd.Flags().IntVarP(&numAugments, "num", "n", 2, "Number of augmentations per sample")

	reportCmd.Flags().StringVarP(&inputPath, "input", "i", "", "Input augmented file path")
	reportCmd.Flags().StringVarP(&outputPath, "output", "o", "", "Output report HTML path")

	rootCmd.AddCommand(runCmd)
	rootCmd.AddCommand(validateCmd)
	rootCmd.AddCommand(reportCmd)
	rootCmd.AddCommand(configInitCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func detectFormat(path string) string {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".csv":
		return "csv"
	case ".json":
		return "json"
	case ".txt":
		return "txt"
	default:
		return "txt"
	}
}

func loadConfig() *config.Config {
	cfg, err := config.Load(cfgFile)
	if err != nil {
		log.Printf("Warning: Using default config - %v", err)
		cfg = config.DefaultConfig()
	}
	
	if inputPath != "" {
		cfg.Input.Path = inputPath
		cfg.Input.Format = detectFormat(inputPath)
	}
	if outputPath != "" {
		cfg.Output.Path = outputPath
		cfg.Output.Format = detectFormat(outputPath)
	}
	if numWorkers > 0 {
		cfg.Parallel.NumWorkers = numWorkers
	}
	if numAugments > 0 {
		cfg.Augment.NumAugments = numAugments
	}
	if targetAugments > 0 {
		cfg.Augment.TargetAugments = targetAugments
	}
	if exactCount {
		cfg.Augment.EnableExactCount = true
	}
	
	return cfg
}

func runAugmentation(cmd *cobra.Command, args []string) {
	cfg := loadConfig()
	
	fmt.Println("🚀 Starting text augmentation...")
	fmt.Printf("  Input: %s\n", cfg.Input.Path)
	if !dryRun {
		fmt.Printf("  Output: %s\n", cfg.Output.Path)
	} else {
		fmt.Println("  Output: Dry run mode - no file output")
	}
	fmt.Printf("  Workers: %d\n", cfg.Parallel.NumWorkers)
	fmt.Printf("  Augments per sample: %d\n", cfg.Augment.NumAugments)
	if cfg.Augment.EnableExactCount {
		fmt.Printf("  Target augments: %d (exact count mode)\n", cfg.Augment.TargetAugments)
	}
	
	p := pipeline.NewAugmentPipeline(cfg)
	p.SetDryRun(dryRun)
	
	stats, err := p.Run()
	if err != nil {
		log.Fatalf("Augmentation failed: %v", err)
	}
	
	stats.Print()
	
	if dryRun {
		printDryRunPreview(p.GetDryRunResults())
	} else {
		reportPath := cfg.Output.Path + "_report.html"
		gen := reporter.NewReportGenerator(stats)
		gen.SetTexts(stats.GetAugmentedTexts())
		if err := gen.GenerateHTML(reportPath); err != nil {
			log.Printf("Warning: Failed to generate report - %v", err)
		} else {
			fmt.Printf("\n📊 Report generated: %s\n", reportPath)
		}
	}
	
	if cfg.Augment.EnableExactCount && len(stats.HardSamples) > 0 {
		stats.PrintHardSamples(5)
	}
	
	fmt.Println("\n✅ Augmentation completed!")
}

func runValidation(cmd *cobra.Command, args []string) {
	cfg := loadConfig()
	fmt.Println("🔍 Running validation...")
	cfg.Output.Path = "/dev/null"
	p := pipeline.NewAugmentPipeline(cfg)
	stats, err := p.Run()
	if err != nil {
		log.Fatalf("Validation failed: %v", err)
	}
	stats.Print()
	fmt.Println("\n✅ Validation completed!")
}

func printDryRunPreview(results []pipeline.DryRunResult) {
	if len(results) == 0 {
		fmt.Println("\n⚠️  No results to preview")
		return
	}
	
	fmt.Println("\n📝 Dry Run Preview (first 10 samples):")
	fmt.Println("=====================================")
	for i, result := range results {
		fmt.Printf("\n[%d] Original:\n    %s\n", i+1, result.Original)
		for j, aug := range result.Augmented {
			fmt.Printf("    Augmented #%d:\n        %s\n", j+1, aug)
		}
	}
	fmt.Println("\n=====================================")
}

func generateReport(cmd *cobra.Command, args []string) {
	fmt.Println("📊 Generating report...")
	
	if inputPath == "" {
		log.Fatal("Please specify input file with -i")
	}
	
	format := detectFormat(inputPath)
	reader, err := io.NewStreamReader(inputPath, format, "text", "label", true)
	if err != nil {
		log.Fatalf("Failed to read input: %v", err)
	}
	defer reader.Close()
	
	stats := &pipeline.Stats{
		StrategyStats:    make(map[string]int64),
		SimilarityScores: []float64{},
		OriginalLabels:   make(map[string]int64),
		AugmentedLabels:  make(map[string]int64),
	}
	
	texts := []string{}
	for {
		item, err := reader.Read()
		if err != nil {
			break
		}
		if item != nil && item.Text != "" {
			stats.ValidCount++
			stats.AugmentedCount++
			texts = append(texts, item.Text)
			
			if item.Label != "" {
				stats.AugmentedLabels[item.Label]++
			}
		}
	}
	stats.OriginalCount = stats.ValidCount
	
	reportPath := outputPath
	if reportPath == "" {
		reportPath = inputPath + "_report.html"
	}
	
	gen := reporter.NewReportGenerator(stats)
	gen.SetTexts(texts)
	if err := gen.GenerateHTML(reportPath); err != nil {
		log.Fatalf("Failed to generate report: %v", err)
	}
	
	fmt.Printf("✅ Report generated: %s\n", reportPath)
}

func generateConfig(cmd *cobra.Command, args []string) {
	cfg := config.DefaultConfig()
	
	if err := cfg.Save(cfgFile); err != nil {
		log.Fatalf("Failed to generate config: %v", err)
	}
	
	fmt.Printf("✅ Configuration file generated: %s\n", cfgFile)
	fmt.Println("\nEdit this file to customize your augmentation pipeline.")
}
