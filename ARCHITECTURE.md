# jexr — JSON Viewer TUI 設計ドキュメント

> このドキュメントは設計を一緒に考えるための叩き台。
> 決定事項は随時更新していく。

---

## 1. 概要・目標

Go 製の JSON Viewer TUI。標準入力から JSON を受け取り、インタラクティブにクエリを編集しながらフィルタリング結果をリアルタイムで確認できる。

**主な機能:**
- jq スタイルのクエリで JSON をフィルタリング
- フィルタリング結果をテキスト表示（JSON Display）
- フィルタリング結果をツリー表示（JSON Tree）

**画面レイアウト:**

```
┌─────────────────────────────────────────┬──────────┐
│  [Filter]> .users                       │          │
├─────────────────────────────────────────│          │
│  [                                      │ ▼ Array  │
│    {                                    │   ▼ 0    │
│      "name": "alice",                   │     name │
│      "age": 30                          │     age  │
│    }                                    │   ▶ 1    │
│  ]                                      │          │
│                                         │          │
└─────────────────────────────────────────┴──────────┘
```

---

## 2. ライブラリ選定: **Bubble Tea + Lipgloss**

- **アーキテクチャ**: Elm 風の `Model / Update / View` パターン。状態管理・イベント処理・描画の責務が明確に分離される
- **テスト容易性**: 公式の `teatest` ライブラリあり。`Update()` が純粋関数なので各ペインを独立してテストできる
- **コミュニティ規模**: GitHub 約 39,000 stars。Charm 社が積極メンテ
- **レイアウト管理**: Lipgloss で宣言的にサイズ・境界線を記述できる
- **エコシステム**: `textinput`（クエリエディタ）、`viewport`（スクロール付きテキスト表示）、`tree-bubble`（コミュニティ製ツリー）が揃っている
- **フォーカス管理**: メッセージベースで予測可能。ペイン間の状態遷移が追いやすい

**Cons:**
- Elm アーキテクチャに慣れるまで時間がかかる。特に「コマンド（Cmd）」の概念が最初は難しい
- `tree-bubble` はコミュニティ製。品質・API の安定性は自前で確認が必要

---

## 3. パッケージ構造（案）

```
jexr/                            module: jexr
├── main.go                      初期化 + Bubble Tea 起動
└── internal/
    ├── domain/
    │   ├── json_processor.go    JSON のパース・クエリによるフィルタリング
    │   ├── query.go             クエリ文字列の編集モデル（rune 列 + 挿入・削除）
    │   ├── tree_builder.go      フィルタ結果 → TreeNode に変換
    │   └── suggester.go         クエリの末尾から Tab 補完候補を生成
    ├── app/
    │   ├── model.go             Bubble Tea の Model（全体状態）
    │   ├── update.go            Bubble Tea の Update（イベント処理）
    │   └── viewmodel.go         各ペインへ渡す状態スナップショット
    └── ui/
        ├── query_editor.go      クエリエディタ ペイン
        ├── json_view.go         JSON テキスト表示 ペイン
        └── tree_view.go         JSON ツリー表示 ペイン
```

---

## 4. コンポーネント設計

### 4-1. domain 層

**`JSONProcessor`**

JSON をパースして保持し、クエリ文字列でフィルタリングした結果を返す。
クエリは `.key` や `.key[0].nested` のような jq サブセット記法を想定。

**`Query`**

クエリ文字列を rune 列として保持する編集モデル。
カーソル位置での挿入・削除をサポートし、文字列として取り出せる。

```go
// query.go
type Query struct{ runes []rune }

func (q *Query) Insert(r rune, idx int)
func (q *Query) Delete(idx int)
func (q *Query) Get() string
func (q *Query) Length() int
```

**`Suggester`**

現在のクエリ文字列を受け取り、末尾の `.` 以降を prefix として親ノードのキー一覧を絞り込んだ補完候補を返す。

```go
// suggester.go
type Suggester struct{}

// GetFieldCandidates はクエリの親ノードのキーを prefix でフィルタして返す。
// 例: query=".users.na" → ["name"]
func (s *Suggester) GetFieldCandidates(jp *JSONProcessor, query string, prefix string) []string
```

**`TreeNode`（新規）**

```go
// tree_builder.go
type NodeKind int
const (
    NodeObject NodeKind = iota
    NodeArray
    NodeScalar
)

type TreeNode struct {
    Key      string     // オブジェクトのキー名 or 配列インデックス
    Value    string     // スカラー値の文字列表現
    Kind     NodeKind
    Children []*TreeNode
    Expanded bool       // ツリーの展開状態
}

// Build は JSON 文字列から TreeNode ツリーを構築する。
// expandDepth で初期展開する階層数を指定する（0 = 全折りたたみ、-1 = 全展開）。
// デフォルト値は 2。
func Build(jsonStr string, expandDepth int) (*TreeNode, error)
```

**domain 層の責務まとめ:**
- `JSONProcessor`: クエリによるフィルタリング
- `Query`: クエリ文字列の編集モデル
- `Suggester`: Tab補完候補生成
- `TreeBuilder`: フィルタ結果 → TreeNode 変換

### 4-2. app 層

Bubble Tea の `Model` がアプリ全体の状態を保持する単一の状態管理者。
`Update()` がキーイベントを受け取り新しい `Model` を返す。UI は `Model` を直接変更しない。

```go
// model.go
type FocusArea int
const (
    FocusQuery FocusArea = iota
    FocusTree
)

type Model struct {
    // 入力
    jsonProcessor *domain.JSONProcessor
    query         *domain.Query
    suggester     *domain.Suggester

    // エディタ状態
    cursorIdx    int
    focus        FocusArea

    // 補完モード
    inSuggestion          bool
    candidates            []string
    candidateIdx          int
    queryBeforeSuggestion string

    // フィルタ結果
    filteredJSON string
    jsonError    string
    treeRoot     *domain.TreeNode

    // ツリーカーソル
    treeCursor   int
    treeItems    []*domain.TreeNode  // 展開済みノードのフラット化リスト

    // スクロール
    jsonOffset   int
}
```

### 4-3. ui 層

Lipgloss でペインをレンダリングする。各ペインは独立した `View()` 関数を持つ。

```go
// Bubble Tea の View() から呼ばれるイメージ
func (m Model) View() string {
    left := lipgloss.JoinVertical(
        lipgloss.Top,
        ui.QueryEditorView(m.QueryEditorVM()),
        ui.JsonView(m.JsonVM()),
    )
    right := ui.TreeView(m.TreeVM())

    return lipgloss.JoinHorizontal(lipgloss.Top, left, right)
}
```

---

## 5. キー操作設計（案）

| キー | フォーカス | 動作 |
|------|-----------|------|
| 文字入力 | クエリエディタ | クエリ編集 |
| Backspace | クエリエディタ | 1文字削除 |
| ← / → | クエリエディタ | カーソル移動 |
| Tab | クエリエディタ | 補完候補表示・循環 |
| ESC | 補完モード | 補完キャンセル |
| Enter | クエリエディタ | フォーカスをツリーに移動（or 確定） |
| ↑ / ↓ | ツリー | ツリーカーソル移動 |
| Space / Enter | ツリー | ノード展開・折りたたみ |
| Tab | ツリー | フォーカスをクエリエディタに戻す |
| Ctrl+C | 全体 | 終了 |

---

## 6. プロダクトバックログ

| フェーズ | アイテム数 | このフェーズで達成できること |
|---------|-----------|--------------------------|
| フェーズ 1: 土台 | 5 件 | Bubble Tea で起動し、3ペインの枠線が表示され、domain 層が動作する |
| フェーズ 2: クエリ + JSON 表示 | 4 件 | クエリを入力するたびに JSON がリアルタイムでフィルタリング・表示される |
| フェーズ 3: JSON Tree | 4 件 | ツリーでノードを展開・折りたたみしながら JSON 構造を閲覧できる |
| フェーズ 4: 仕上げ | 4 件 | ペイン間フォーカス切り替え・ツリー↔クエリ連動・リサイズ・CLIオプションが使える |

---

## フェーズ 1: 土台（JX-001〜JX-005）

### JX-001: go mod init + Bubble Tea / Lipgloss を導入して起動できる

**実装内容**
- `go mod init jexr` でモジュール初期化
- `go get github.com/charmbracelet/bubbletea` / `lipgloss` を追加
- 最小限の `Model` / `Update` / `View` を実装して "Hello, jexr" を表示
- Ctrl+C で終了

**API ヒント**
```go
import (
    tea "github.com/charmbracelet/bubbletea"
)

type model struct{}

func (m model) Init() tea.Cmd                           { return nil }
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {
    case tea.KeyMsg:
        if msg.Type == tea.KeyCtrlC { return m, tea.Quit }
    }
    return m, nil
}
func (m model) View() string { return "Hello, jexr\n" }

func main() {
    p := tea.NewProgram(model{})
    if _, err := p.Run(); err != nil {
        log.Fatal(err)
    }
}
```

**完了条件**
- OK: `go run .` で起動し "Hello, jexr" が表示される
- OK: Ctrl+C でターミナルが元の状態に戻って終了する
- NG: 終了後にターミナルが TUI モードのままになってはいけない

---

### JX-002: 3ペインの基本レイアウトを表示できる

**実装内容**
- `tea.WindowSizeMsg` でターミナルサイズを取得
- Lipgloss でクエリエディタ（上左）・JSON 表示（下左）・JSON ツリー（右）の枠線を描画
- 各ペインにプレースホルダーテキストを表示（静的でよい）
- 左ペインの幅を 70%、右ペインを 30% に設定

**API ヒント**
```go
import "github.com/charmbracelet/lipgloss"

var (
    borderStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder())
    queryPane   = borderStyle.Width(leftW).Height(3)
    jsonPane    = borderStyle.Width(leftW).Height(jsonH)
    treePane    = borderStyle.Width(rightW).Height(totalH)
)

func (m model) View() string {
    left := lipgloss.JoinVertical(lipgloss.Top,
        queryPane.Render("[Filter]> "),
        jsonPane.Render("{}"),
    )
    right := treePane.Render("(tree)")
    return lipgloss.JoinHorizontal(lipgloss.Top, left, right)
}

// Update 内でターミナルサイズを受け取る
case tea.WindowSizeMsg:
    m.width, m.height = msg.Width, msg.Height
```

**完了条件**
- OK: 起動するとクエリ・JSON・ツリーの 3 ペインが枠線つきで表示される
- OK: ターミナルをリサイズすると枠線が追従する
- NG: ペインがターミナル幅を超えてはみ出してはいけない

---

### JX-003: JSONProcessor を実装できる（パース + フィルタリング）

**実装内容**
- `io.ReadAll(os.Stdin)` で JSON を読み込む
- `github.com/bitly/go-simplejson` でパース
- ドットパス記法（`.key`, `.key[0].nested`）でフィルタリングする `Filter(query string) (string, error)` を実装
- Navigate(query string) でノードを辿る内部ロジックを切り出す（Suggester と共用するため）

**API ヒント**
```go
import (
    simplejson "github.com/bitly/go-simplejson"
    jsoniter   "github.com/json-iterator/go"
)

type JSONProcessor struct{ root *simplejson.Json }

func NewJSONProcessor(data []byte) (*JSONProcessor, error) {
    js, err := simplejson.NewJson(data)
    if err != nil { return nil, err }
    return &JSONProcessor{root: js}, nil
}

func (j *JSONProcessor) Filter(query string) (string, error) {
    node, err := j.Navigate(query)
    if err != nil { return "", err }
    out, err := jsoniter.ConfigDefault.MarshalIndent(node.Interface(), "", "  ")
    return string(out), err
}
```

**完了条件**
- OK: `Filter(".")` でルート JSON 全体が整形済み文字列で返る
- OK: `Filter(".users[0].name")` でネストしたフィールドが返る
- OK: 存在しないキーを指定するとエラーが返り、パニックしない
- NG: `.` だけの入力でパニックしてはいけない

---

### JX-004: Query 型を実装できる（rune 列 + 挿入・削除）

**実装内容**
- `[]rune` でクエリ文字列を保持する `Query` 型を実装
- カーソル位置への挿入・削除をサポート

**API ヒント**
```go
import "slices"

type Query struct{ runes []rune }

func (q *Query) Insert(r rune, idx int) {
    q.runes = slices.Insert(q.runes, idx, r)
}
func (q *Query) Delete(idx int) {
    q.runes = slices.Delete(q.runes, idx, idx+1)
}
func (q *Query) Set(s string)   { q.runes = []rune(s) }
func (q *Query) Get() string    { return string(q.runes) }
func (q *Query) Length() int    { return len(q.runes) }
```

**完了条件**
- OK: `Insert` でカーソル位置に文字が挿入される
- OK: `Delete` で指定位置の文字が削除される
- OK: 空の状態で `Delete` を呼んでもパニックしない
- OK: 日本語など Unicode 文字が正しく扱われる

---

### JX-005: Suggester を実装できる（Tab 補完候補生成）

**実装内容**
- クエリ末尾の最後の `.` を境にして `parentQuery` と `prefix` に分解
- `JSONProcessor.Navigate(parentQuery)` で親ノードを取得し、キー一覧を `prefix` でフィルタ
- ソートして返す

**API ヒント**
```go
import (
    "sort"
    "strings"
)

type Suggester struct{}

func (s *Suggester) GetFieldCandidates(jp *JSONProcessor, query, prefix string) []string {
    lastDot := strings.LastIndex(query, ".")
    if lastDot < 0 { return nil }
    parentQuery := query[:lastDot+1]
    if parentQuery == "" { parentQuery = "." }

    node, err := jp.Navigate(parentQuery)
    if err != nil { return nil }
    m, err := node.Map()
    if err != nil { return nil }  // オブジェクトでなければ候補なし

    var keys []string
    for k := range m {
        if strings.HasPrefix(k, prefix) { keys = append(keys, k) }
    }
    sort.Strings(keys)
    return keys
}
```

**完了条件**
- OK: `query=".users.na"` で `["name"]` が返る
- OK: `query="."` で全キーが返る
- OK: 現在ノードが配列・スカラーのとき空スライスが返る
- NG: `Navigate` エラー時にパニックしてはいけない

---

## フェーズ 2: クエリ + JSON 表示（JX-006〜JX-009）

### JX-006: クエリエディタで文字入力・削除・カーソル移動ができる

**実装内容**
- `tea.KeyMsg` で文字入力（`KeyRunes`）・Backspace・← →（`KeyLeft` / `KeyRight`、`ctrl+b` / `ctrl+f`）を処理
- `model` に `query *domain.Query` と `cursorIdx int` を保持
- キー操作のたびに `Update` が新しい `model` を返す

**API ヒント**
```go
case tea.KeyMsg:
    switch msg.Type {
    case tea.KeyRunes:
        for _, r := range msg.Runes {
            m.query.Insert(r, m.cursorIdx)
            m.cursorIdx++
        }
    case tea.KeyBackspace:
        if m.cursorIdx > 0 {
            m.cursorIdx--
            m.query.Delete(m.cursorIdx)
        }
    case tea.KeyLeft, tea.KeyCtrlB:
        if m.cursorIdx > 0 { m.cursorIdx-- }
    case tea.KeyRight, tea.KeyCtrlF:
        if m.cursorIdx < m.query.Length() { m.cursorIdx++ }
    }
```

**完了条件**
- OK: 文字入力するとクエリエディタ ペインに反映される
- OK: Backspace で末尾の文字が削除される
- OK: ← → でカーソルが移動し、カーソル位置に文字が挿入される
- OK: 日本語入力が文字化けしない
- NG: カーソルがクエリ長を超えてはいけない

---

### JX-007: クエリ変更で JSON がリアルタイムフィルタリングされる

**実装内容**
- `Update` 内でクエリ変更後に `JSONProcessor.Filter(query.Get())` を呼ぶ
- 結果を `model.filteredJSON string` と `model.jsonError string` に格納
- `View` で `filteredJSON`（またはエラーメッセージ）を JSON 表示ペインに描画

**API ヒント**
```go
// Update 内でクエリ変更後に呼ぶ
func (m model) applyFilter() model {
    result, err := m.jsonProcessor.Filter(m.query.Get())
    if err != nil {
        m.jsonError = err.Error()
        m.filteredJSON = ""
    } else {
        m.filteredJSON = result
        m.jsonError = ""
    }
    return m
}

// View 内
content := m.filteredJSON
if m.jsonError != "" {
    content = lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Render(m.jsonError)
}
```

**完了条件**
- OK: `.users` と入力するたびに JSON ペインがリアルタイムで更新される
- OK: クエリが不正なとき JSON ペインにエラーメッセージが赤字で表示される
- OK: クエリを消して `.` に戻ると元の JSON 全体が表示される

---

### JX-008: Tab 補完で候補表示・循環・確定・キャンセルができる

**実装内容**
- `Tab`: `Suggester.GetFieldCandidates` で候補取得 → 補完モードに移行
- 補完モード中の `Tab`: 次候補に循環移動
- 補完モード中の `Enter`: 選択候補をクエリに反映してノーマルモードに戻る
- `ESC`: 補完モードを解除してクエリを補完開始前の値に戻す

**API ヒント**
```go
// model に追加するフィールド
inSuggestion          bool
candidates            []string
candidateIdx          int
queryBeforeSuggestion string

// Tab 処理
case tea.KeyTab:
    if !m.inSuggestion {
        qs := m.query.Get()
        lastDot := strings.LastIndex(qs, ".")
        prefix := ""
        if lastDot >= 0 { prefix = qs[lastDot+1:] }
        cands := m.suggester.GetFieldCandidates(m.jsonProcessor, qs, prefix)
        if len(cands) > 0 {
            m.inSuggestion = true
            m.candidates = cands
            m.candidateIdx = 0
            m.queryBeforeSuggestion = qs
        }
    } else {
        m.candidateIdx = (m.candidateIdx + 1) % len(m.candidates)
    }
```

**完了条件**
- OK: `.` の状態で Tab を押すとルートキーの候補が表示される
- OK: `.na` の状態で Tab を押すと `na` に前方マッチするキーのみ候補に出る
- OK: Tab 複数回で候補が循環する
- OK: Enter で選択候補がクエリに反映される
- OK: ESC でクエリが補完前に戻り、候補リストが消える
- NG: JSON がオブジェクトでないとき候補が表示されてはいけない

---

### JX-009: JSON 表示ペインをスクロールできる

**実装内容**
- `model` に `jsonOffset int` を保持
- `Ctrl+J` / `↓`: `jsonOffset++`（最大 = 総行数 - 表示可能行数）
- `Ctrl+K` / `↑`: `jsonOffset--`（最小 0）
- `View` では `filteredJSON` を改行で分割し `jsonOffset` 行目から表示

**API ヒント**
```go
case tea.KeyCtrlJ:
    lines := strings.Split(m.filteredJSON, "\n")
    if m.jsonOffset < len(lines)-1 { m.jsonOffset++ }
case tea.KeyCtrlK:
    if m.jsonOffset > 0 { m.jsonOffset-- }

// View 内でのスライス
lines := strings.Split(m.filteredJSON, "\n")
visible := lines[m.jsonOffset:]
// 表示可能行数に切り詰める
if len(visible) > m.jsonPaneHeight { visible = visible[:m.jsonPaneHeight] }
```

**完了条件**
- OK: 縦に長い JSON で Ctrl+J を押すと表示が 1 行下にスクロールする
- OK: 先頭で Ctrl+K を押しても `jsonOffset` が 0 のまま安定する
- OK: クエリが変わって JSON が更新されると `jsonOffset` が 0 にリセットされる
- NG: スクロール後にクエリ行が JSON で上書きされてはいけない

---

## フェーズ 3: JSON Tree（JX-010〜JX-013）

### JX-010: TreeBuilder で JSON 文字列から TreeNode ツリーを構築できる

**実装内容**
- `NodeKind`（Object / Array / Scalar）と `TreeNode` 型を定義
- `Build(jsonStr string, expandDepth int) (*TreeNode, error)` を実装
- `expandDepth` の深さまで `Expanded = true` を設定（0 = 全折りたたみ、-1 = 全展開）
- デフォルト値は 2

**API ヒント**
```go
type NodeKind int
const (
    NodeObject NodeKind = iota
    NodeArray
    NodeScalar
)

type TreeNode struct {
    Key      string
    Value    string
    Kind     NodeKind
    Children []*TreeNode
    Expanded bool
}

func Build(jsonStr string, expandDepth int) (*TreeNode, error) {
    var raw interface{}
    if err := json.Unmarshal([]byte(jsonStr), &raw); err != nil {
        return nil, err
    }
    return buildNode("root", raw, 0, expandDepth), nil
}

func buildNode(key string, v interface{}, depth, expandDepth int) *TreeNode {
    node := &TreeNode{Key: key}
    node.Expanded = expandDepth < 0 || depth < expandDepth
    switch val := v.(type) {
    case map[string]interface{}:
        node.Kind = NodeObject
        for k, child := range val {
            node.Children = append(node.Children, buildNode(k, child, depth+1, expandDepth))
        }
    case []interface{}:
        node.Kind = NodeArray
        for i, child := range val {
            node.Children = append(node.Children, buildNode(strconv.Itoa(i), child, depth+1, expandDepth))
        }
    default:
        node.Kind = NodeScalar
        node.Value = fmt.Sprintf("%v", val)
    }
    return node
}
```

**完了条件**
- OK: `expandDepth=2` で第 2 階層まで `Expanded=true` になる
- OK: `expandDepth=0` で root 以外すべて `Expanded=false` になる
- OK: `expandDepth=-1` で全ノード `Expanded=true` になる
- OK: 不正な JSON を渡すとエラーが返り、パニックしない

---

### JX-011: TreeView でツリーをレンダリングできる

**実装内容**
- `Flatten(root *TreeNode) []*TreeNode` で展開済みノードをフラットリストに変換
- `Render(node, depth, isSelected) string` で 1 ノード分の表示文字列を生成
- `▼`（展開中 Object/Array）/ `▶`（折りたたみ中）/ 値（Scalar）を先頭に付ける
- depth に応じて `  ` でインデント

**API ヒント**
```go
func Flatten(node *TreeNode) []*TreeNode {
    items := []*TreeNode{node}
    if node.Expanded {
        for _, child := range node.Children {
            items = append(items, Flatten(child)...)
        }
    }
    return items
}

func RenderNode(node *TreeNode, depth int) string {
    indent := strings.Repeat("  ", depth)
    switch node.Kind {
    case NodeScalar:
        return fmt.Sprintf("%s%s: %s", indent, node.Key, node.Value)
    default:
        icon := "▶"
        if node.Expanded { icon = "▼" }
        return fmt.Sprintf("%s%s %s", indent, icon, node.Key)
    }
}
```

**完了条件**
- OK: 展開中ノードは `▼`、折りたたみ中ノードは `▶` が表示される
- OK: 深さに応じてインデントされる
- OK: スカラー値はキーと値が `key: value` 形式で表示される
- NG: 折りたたんだノードの子ノードが表示されてはいけない

---

### JX-012: ツリーカーソルを上下移動できる

**実装内容**
- `model` に `treeCursor int` と `treeItems []*TreeNode` を保持
- フォーカスがツリーにある場合のみ ↑/↓ でカーソル移動
- カーソル位置のノードをハイライトスタイルで描画

**API ヒント**
```go
// ツリーフォーカス時のキー処理
case tea.KeyUp:
    if m.focus == FocusTree && m.treeCursor > 0 {
        m.treeCursor--
    }
case tea.KeyDown:
    if m.focus == FocusTree && m.treeCursor < len(m.treeItems)-1 {
        m.treeCursor++
    }

// View 内でのハイライト
highlight := lipgloss.NewStyle().Background(lipgloss.Color("4")).Foreground(lipgloss.Color("15"))
normal    := lipgloss.NewStyle()
for i, node := range m.treeItems {
    line := RenderNode(node, depth(node))
    if i == m.treeCursor {
        line = highlight.Render(line)
    } else {
        line = normal.Render(line)
    }
}
```

**完了条件**
- OK: ↓ を押すとカーソルが次のノードに移動してハイライトされる
- OK: ↑ を押すとカーソルが前のノードに移動する
- OK: 先頭・末尾でカーソルが範囲外に出ない
- NG: クエリエディタにフォーカスがあるとき ↑/↓ でツリーカーソルが動いてはいけない

---

### JX-013: ノードを展開・折りたたみできる

**実装内容**
- ツリーフォーカス時に `Space` または `Enter` でカーソル位置ノードの `Expanded` をトグル
- トグル後に `Flatten` を再実行して `treeItems` を更新
- `treeCursor` が範囲外になる場合はクランプする

**API ヒント**
```go
case tea.KeySpace, tea.KeyEnter:
    if m.focus == FocusTree {
        node := m.treeItems[m.treeCursor]
        if node.Kind != NodeScalar {
            node.Expanded = !node.Expanded
            m.treeItems = Flatten(m.treeRoot)
            // カーソルが範囲外になったらクランプ
            if m.treeCursor >= len(m.treeItems) {
                m.treeCursor = len(m.treeItems) - 1
            }
        }
    }
```

**完了条件**
- OK: `▶` ノードで Space を押すと `▼` になり子ノードが表示される
- OK: `▼` ノードで Space を押すと `▶` になり子ノードが非表示になる
- OK: Scalar ノードで Space を押しても何も起きない
- OK: 折りたたみ後に子を選択していた場合、カーソルが親ノードに移動する

---

## フェーズ 4: 仕上げ（JX-014〜JX-017）

### JX-014: クエリエディタとツリー間でフォーカスを切り替えられる

**実装内容**
- `model` に `focus FocusArea`（`FocusQuery` / `FocusTree`）を保持
- クエリエディタフォーカス時の `Tab`（または `Enter`）でツリーへ移動
- ツリーフォーカス時の `Tab` でクエリエディタへ戻る
- フォーカスされているペインの枠線スタイルを変更して視覚的に区別する

**API ヒント**
```go
activeBorder   := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("4"))
inactiveBorder := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("8"))

// View 内
queryStyle := inactiveBorder
treeStyle  := inactiveBorder
if m.focus == FocusQuery { queryStyle = activeBorder }
if m.focus == FocusTree  { treeStyle  = activeBorder }
```

**完了条件**
- OK: 起動時はクエリエディタにフォーカスがある
- OK: Tab でフォーカスがツリーに移動し、枠線色が変わる
- OK: ツリーフォーカス中に Tab でクエリエディタに戻る
- NG: フォーカスがツリーのとき文字キーでクエリが編集されてはいけない

---

### JX-015: ツリーのノード選択でクエリが自動入力される

**実装内容**
- ツリーフォーカス時にカーソル位置のノードから root までのパスを計算して jq パス文字列に変換
- `Enter`（展開・折りたたみ以外の用途として）または専用キー（`Ctrl+Enter` など）でクエリに反映
- クエリ変更後は `applyFilter()` を呼んで両ペインを更新

**API ヒント**
```go
// TreeNode にパス情報を持たせるか、Flatten 時に計算する
func NodePath(items []*TreeNode, idx int) string {
    // root → 選択ノードまでのキー列から jq パスを組み立てる
    // 例: root > users > 0 > name → ".users[0].name"
}

case tea.KeyCtrlSpace:  // または専用キー
    if m.focus == FocusTree {
        path := NodePath(m.treeItems, m.treeCursor)
        m.query.Set(path)
        m.cursorIdx = m.query.Length()
        m = m.applyFilter()
    }
```

**完了条件**
- OK: ツリーで `.users[0].name` に対応するノードを選択してキーを押すと、クエリエディタに `.users[0].name` が入力される
- OK: クエリ反映後に JSON ペインが即時更新される
- NG: Scalar ノードでも配列インデックスノードでもパスが正しく組み立てられること

---

### JX-016: ターミナルリサイズに対応できる

**実装内容**
- `tea.WindowSizeMsg` を受け取って `model.width` / `model.height` を更新
- 各ペインの幅・高さを再計算して Lipgloss スタイルに反映
- リサイズ後に即座に再描画される（Bubble Tea の `View` が自動で呼ばれる）

**API ヒント**
```go
case tea.WindowSizeMsg:
    m.width  = msg.Width
    m.height = msg.Height
    // ペインサイズを再計算
    m.leftW  = m.width * 7 / 10
    m.rightW = m.width - m.leftW - 2  // 境界線の分を引く
    m.jsonH  = m.height - 5           // クエリ行・枠線の分を引く
```

**完了条件**
- OK: ターミナルを縮小してもレイアウトが崩れない
- OK: ターミナルを拡大すると各ペインが広がる
- NG: リサイズ後に文字が欠けたり、枠線が重なってはいけない

---

### JX-017: `--expand-depth` オプションを実装できる

**実装内容**
- `flag.IntVar` で `--expand-depth` フラグを定義（デフォルト: 2）
- `0 = 全折りたたみ`、`-1 = 全展開`、`N > 0 = N 階層まで展開`
- 起動時に `TreeBuilder.Build(jsonStr, expandDepth)` に渡す

**API ヒント**
```go
var expandDepth int
flag.IntVar(&expandDepth, "expand-depth", 2,
    "initial tree expand depth (0=collapse all, -1=expand all)")
flag.Parse()

// stdin 読み込み後
data, _ := io.ReadAll(os.Stdin)
treeRoot, _ := domain.Build(string(data), expandDepth)
```

**完了条件**
- OK: `echo '...' | jexr --expand-depth 1` で第 1 階層のみ展開した状態で起動する
- OK: `--expand-depth 0` で全ノードが折りたたまれた状態で起動する
- OK: `--expand-depth -1` で全ノードが展開された状態で起動する
- OK: フラグ未指定時は `--expand-depth 2` と同じ動作になる

---

## 7. 決定事項

| 項目 | 決定内容 |
|------|---------|
| プロジェクト名 | **jexr** |
| ライブラリ | **Bubble Tea + Lipgloss** |
| ツリー初期展開 | `--expand-depth`でパラメータ化、デフォルト **2** |
| ツリー↔クエリ連動 | **採用**（ツリー選択 → クエリ自動入力） |
