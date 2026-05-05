package domain

import "slices"

// Query はクエリ文字列を rune 列として保持する編集モデル。
// []rune で管理することで、日本語などのマルチバイト文字を1文字単位で扱える。
type Query struct {
	runes []rune
}

// Insert は idx の位置に rune r を挿入する。
func (q *Query) Insert(r rune, idx int) {
	q.runes = slices.Insert(q.runes, idx, r)
}

// Delete は idx の位置の文字を削除する。
// idx が範囲外の場合は何もしない。
func (q *Query) Delete(idx int) {
	if idx < 0 || idx >= len(q.runes) {
		return
	}
	q.runes = slices.Delete(q.runes, idx, idx+1)
}

// Set はクエリ文字列をまとめて置き換える。
func (q *Query) Set(s string) {
	q.runes = []rune(s)
}

// Get はクエリ文字列を返す。
func (q *Query) Get() string {
	return string(q.runes)
}

// Length はクエリの文字数を返す（バイト数ではなく rune 数）。
func (q *Query) Length() int {
	return len(q.runes)
}
