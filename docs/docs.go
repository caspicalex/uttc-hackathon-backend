package docs

import _ "embed"

/* 軽量 RAG を設計するために knowledge/ ディレクトリ下を読み込むためのファイル
Go のコンパイラディレクティブとして //go:embed を各 var の直前に記述している */

//go:embed knowledge/site-guide.md
var SiteGuide string

//go:embed knowledge/faq.jsonl
var FAQJSONL string
