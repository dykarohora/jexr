// Package domain は jexr のコアビジネスロジックを提供する。
package domain

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	simplejson "github.com/bitly/go-simplejson"
	jsoniter "github.com/json-iterator/go"
)

// JSONProcessor はパース済みの JSON ドキュメントを保持し、フィルタリングとノード探索を提供する。
type JSONProcessor struct {
	root *simplejson.Json
}

// NewJSONProcessor は data を JSON としてパースし、JSONProcessor を返す。
// data が不正な JSON の場合はエラーを返す。
func NewJSONProcessor(data []byte) (*JSONProcessor, error) {
	js, err := simplejson.NewJson(data)
	if err != nil {
		return nil, err
	}
	return &JSONProcessor{root: js}, nil
}

// Filter は query で指定したノードを探索し、整形済みの JSON 文字列として返す。
// query にはドットパス記法を使う（例: "."、".users"、".users[0].name"）。
func (j *JSONProcessor) Filter(query string) (string, error) {
	node, err := j.Navigate(query)
	if err != nil {
		return "", err
	}
	out, err := jsoniter.ConfigDefault.MarshalIndent(node.Interface(), "", "  ")
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// Navigate はドットパス記法のクエリに従って JSON ツリーを辿り、該当ノードを返す。
// "." または "" はルートノードを返す。Filter と Suggester の両方から使われる。
func (j *JSONProcessor) Navigate(query string) (*simplejson.Json, error) {
	query = strings.TrimSpace(query)
	if query == "" || query == "." {
		return j.root, nil
	}

	path := strings.TrimPrefix(query, ".")
	if path == "" {
		return j.root, nil
	}

	node := j.root
	for segment := range strings.SplitSeq(path, ".") {
		if segment == "" {
			continue
		}
		var err error
		node, err = traverseSegment(node, segment)
		if err != nil {
			return nil, err
		}
	}
	return node, nil
}

// arrayIndexRe は配列インデックスを含むパスセグメント（例: "users[0]", "[0]"）にマッチする。
// キャプチャグループ: (1) ブラケット前のキー名, (2) インデックス数値, (3) 残りのブラケット列。
var arrayIndexRe = regexp.MustCompile(`^([^\[]*)\[(\d+)\](.*)$`)

// traverseSegment はドット区切りの1セグメントを解決する。
// "users[0]" や "[0][1]" のような配列インデックスは再帰呼び出しで処理する。
func traverseSegment(node *simplejson.Json, segment string) (*simplejson.Json, error) {
	m := arrayIndexRe.FindStringSubmatch(segment)
	// 配列ではない
	if m == nil {
		mp, err := node.Map()
		if err != nil {
			return nil, fmt.Errorf("cannot index into non-object with key %q", segment)
		}
		if _, ok := mp[segment]; !ok {
			return nil, fmt.Errorf("key %q not found", segment)
		}
		return node.Get(segment), nil
	}

	// m[1] = ブラケット前のキー名, m[2] = インデックス, m[3] = 残りのブラケット列（例: "[1]"）
	key, idxStr, rest := m[1], m[2], m[3]

	var cur *simplejson.Json
	if key == "" {
		cur = node
	} else {
		cur = node.Get(key)
	}

	idx, _ := strconv.Atoi(idxStr)
	arr, err := cur.Array()
	if err != nil {
		return nil, fmt.Errorf("key %q is not an array", key)
	}
	if idx < 0 || idx >= len(arr) {
		return nil, fmt.Errorf("index %d out of range (len=%d)", idx, len(arr))
	}
	cur = cur.GetIndex(idx)

	if rest != "" {
		return traverseSegment(cur, rest)
	}
	return cur, nil
}
