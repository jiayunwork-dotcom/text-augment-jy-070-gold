package strategies

import (
	"fmt"
	"strings"

	"github.com/text-augment/augment/pkg/config"
)

type StrategyChain struct {
	strategies []AugmentStrategy
	names      []string
}

func NewStrategyChain(chainCfg []config.StrategyConfig, tfidf *TFIDFCalculator) (*StrategyChain, error) {
	chain := &StrategyChain{
		strategies: []AugmentStrategy{},
		names:      []string{},
	}

	for _, stratCfg := range chainCfg {
		strat, ok := GetStrategy(stratCfg.Name, tfidf)
		if !ok {
			return nil, fmt.Errorf("strategy not found: %s", stratCfg.Name)
		}
		strat.SetParams(stratCfg.Parameters)
		chain.strategies = append(chain.strategies, strat)
		chain.names = append(chain.names, stratCfg.Name)
	}

	return chain, nil
}

func (sc *StrategyChain) Name() string {
	return "chain:" + strings.Join(sc.names, "->")
}

func (sc *StrategyChain) Augment(text string, lang string) (string, error) {
	var err error
	current := text

	for i, strat := range sc.strategies {
		current, err = strat.Augment(current, lang)
		if err != nil {
			return "", fmt.Errorf("chain step %d (%s) failed: %w", i, sc.names[i], err)
		}
		if current == "" {
			return "", fmt.Errorf("chain step %d (%s) produced empty text", i, sc.names[i])
		}
	}

	return current, nil
}

func (sc *StrategyChain) SetParams(params map[string]interface{}) {
}

func (sc *StrategyChain) IsEmpty() bool {
	return len(sc.strategies) == 0
}

func (sc *StrategyChain) StrategyNames() []string {
	names := make([]string, len(sc.names))
	copy(names, sc.names)
	return names
}
