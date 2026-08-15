# Text Augment - 文本数据增强工具

一个功能强大的Go语言文本增强工具，用于NLP模型训练的样本扩充，支持中英文双语。

## 功能特性

### 1. 基础增强策略
- **同义词替换**: 随机替换句中非停用词为同义词，支持中英文同义词词典
- **随机插入**: 在句中随机位置插入同义词
- **随机删除**: 按概率随机删除句中的词
- **随机交换**: 随机交换句中两个词的位置
- **TF-IDF替换**: 优先替换低权重词，保留高信息量词

### 2. 上下文感知增强（接口框架）
- **MLM掩码预测**: 预训练语言模型填充接口
- **回译增强**: 翻译API/本地模型接口
- **GPT改写**: 大语言模型API接口

### 3. 标签保持验证
- 语义相似度检查（余弦相似度）
- 困惑度过滤接口
- 长度约束检查（±30%）

### 4. 批量处理Pipeline
- 支持CSV/JSON/TXT多格式输入
- YAML配置文件定义增强流水线
- 多进程并行处理
- 断点续传功能
- 进度显示

### 5. 质量统计报告
- 数据量对比统计
- 各策略样本分布
- HTML可视化报告（含Chart.js图表）
- 标签分布对比

### 6. 中英文双语支持
- 自动语言检测
- 中文分词处理
- 中英文同义词词典

## 快速开始

### 编译
```bash
go build -o augment ./cmd/augment
```

### 生成配置文件
```bash
./augment config-init
```

### 运行增强
```bash
./augment run -i input.txt -o output.json -n 2 -w 4
```

## CLI命令

```bash
augment [command]

Available Commands:
  run         执行文本增强
  validate    仅做质量检查
  report      生成统计报告
  config-init 生成配置模板
```

### 参数说明
- `-c, --config`: 配置文件路径 (默认: config.yaml)
- `-i, --input`: 输入文件路径
- `-o, --output`: 输出文件路径
- `-w, --workers`: 并行进程数
- `-n, --num`: 每条原文生成的增强样本数

## 配置文件说明

```yaml
input:
  path: input.txt
  format: txt          # txt/csv/json
  text_col: text
  label_col: label
  has_header: true

output:
  path: output.json
  format: json

augment:
  num_augments: 2
  language: auto       # auto/zh/en
  strategies:
    - name: synonym_replace
      weight: 1.0
      parameters:
        replace_ratio: 0.2
    - name: random_delete
      weight: 0.8
      parameters:
        delete_prob: 0.1
    - name: random_insert
      weight: 0.5
      parameters:
        insert_count: 1
    - name: random_swap
      weight: 0.5
      parameters:
        swap_count: 1
    - name: tfidf_replace
      weight: 0.7
      parameters:
        replace_ratio: 0.2

validation:
  enable_similarity: true
  similarity_threshold: 0.7
  enable_perplexity: false
  max_perplexity: 100
  enable_length_check: true
  max_length_ratio: 0.3

parallel:
  num_workers: 4

checkpoint:
  enable: true
  path: checkpoint.json
  interval: 100
```

## 作为Go库使用

```go
package main

import (
    "fmt"
    "github.com/text-augment/augment"
    "github.com/text-augment/augment/pkg/config"
)

func main() {
    cfg := config.DefaultConfig()
    cfg.Input.Path = "input.txt"
    cfg.Output.Path = "output.json"
    
    ta := augment.NewTextAugmenter(cfg)
    
    // 单条文本增强
    results, _ := ta.AugmentText("今天天气很好")
    for _, r := range results {
        fmt.Println(r)
    }
    
    // 批量处理
    stats, _ := ta.RunPipeline()
    stats.Print()
}
```

## 支持的策略

| 策略名称 | 说明 | 参数 |
|---------|------|------|
| synonym_replace | 同义词替换 | replace_ratio |
| random_insert | 随机插入 | insert_count |
| random_delete | 随机删除 | delete_prob |
| random_swap | 随机交换 | swap_count |
| tfidf_replace | TF-IDF替换 | replace_ratio |
| mlm_mask | MLM掩码预测 | model_url, api_key |
| back_translation | 回译 | api_url, api_key |
| gpt_rewrite | GPT改写 | api_url, api_key, level |

## 项目结构

```
text-augment/
├── cmd/augment/          # CLI入口
├── pkg/
│   ├── config/          # 配置管理
│   ├── tokenizer/       # 分词器
│   ├── thesaurus/       # 同义词词典
│   ├── strategies/      # 增强策略
│   ├── validator/       # 验证模块
│   ├── io/              # 输入输出
│   ├── pipeline/        # 处理流水线
│   └── reporter/        # 统计报告
├── internal/utils/      # 工具函数
└── augment.go           # 库接口
```

## License

MIT
