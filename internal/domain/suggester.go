package domain

import (
	"sort"
	"strings"
)

// Suggester はクエリ文字列から補完候補を生成する。
type Suggester struct {
	jp *JSONProcessor
}

// NewSuggester は JSONProcessor を受け取り Suggester を返す。
func NewSuggester(jp *JSONProcessor) *Suggester {
	return &Suggester{jp: jp}
}

// Suggest はクエリの最後のドット以降を prefix として、親ノードのキー一覧をフィルタして返す。
// ノードがオブジェクトでない場合や Navigate エラーの場合は空スライスを返す。
func (s *Suggester) Suggest(query string) []string {
	parentQuery, prefix := splitAtLastDot(query)

	node, err := s.jp.Navigate(parentQuery)
	if err != nil {
		return []string{}
	}

	m, err := node.Map()
	if err != nil {
		return []string{}
	}

	var keys []string
	for k := range m {
		if strings.HasPrefix(k, prefix) {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	return keys
}

// splitAtLastDot はクエリを最後のドットで parentQuery と prefix に分割する。
// "." → (".", ""), ".users.na" → (".users", "na"), ".us" → (".", "us")
func splitAtLastDot(query string) (parentQuery, prefix string) {
	idx := strings.LastIndex(query, ".")
	if idx < 0 {
		return ".", query
	}
	parent := query[:idx]
	if parent == "" {
		parent = "."
	}
	return parent, query[idx+1:]
}
