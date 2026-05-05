package domain

import "slices"

// Query はクエリ文字列と編集カーソルを一体として保持する編集モデル。
// 不変条件: 0 <= cursorIdx <= len(runes)
type Query struct {
	runes     []rune
	cursorIdx int
}

// Insert はカーソル位置に rune r を挿入し、カーソルを1進める。
func (q *Query) Insert(r rune) {
	q.runes = slices.Insert(q.runes, q.cursorIdx, r)
	q.cursorIdx++
}

// DeleteBefore はカーソル左の文字を削除しカーソルを1戻す。
// カーソルが先頭のときは何もしない。
func (q *Query) DeleteBefore() {
	if q.cursorIdx == 0 {
		return
	}
	q.cursorIdx--
	q.runes = slices.Delete(q.runes, q.cursorIdx, q.cursorIdx+1)
}

// MoveLeft はカーソルを1つ左に移動する。先頭より左には移動しない。
func (q *Query) MoveLeft() {
	if q.cursorIdx > 0 {
		q.cursorIdx--
	}
}

// MoveRight はカーソルを1つ右に移動する。末尾より右には移動しない。
func (q *Query) MoveRight() {
	if q.cursorIdx < len(q.runes) {
		q.cursorIdx++
	}
}

// Set はクエリ文字列をまとめて置き換え、カーソルを末尾に移動する。
func (q *Query) Set(s string) {
	q.runes = []rune(s)
	q.cursorIdx = len(q.runes)
}

// Get はクエリ文字列を返す。
func (q *Query) Get() string {
	return string(q.runes)
}

// Length はクエリの文字数を返す（バイト数ではなく rune 数）。
func (q *Query) Length() int {
	return len(q.runes)
}

// CursorIdx は現在のカーソル位置を返す。
func (q *Query) CursorIdx() int {
	return q.cursorIdx
}
