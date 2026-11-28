# work-notes

エージェントの作業を、人間が置き去りにされない形で残すための手順書と CLI。作業 1 件 = `~/work-notes` のフォルダ 1 つ。

```sh
go build -o bin/work-notes . && ln -s "$PWD/bin/work-notes" ~/.local/bin/work-notes
work-notes --skill   # 手順書（SKILL.md、バイナリに埋め込み）を表示する
```

```sh
work-notes new fix-login "ログインの不具合を直す"   # フォルダ・task.json・context.md を作る
work-notes record fix-login simplify "指摘 2 件を反映"
work-notes next fix-login "PR 本文と図"
work-notes todo fix-login "再現テストを書く"
work-notes check fix-login 1
work-notes link fix-login owner/repo#12
work-notes ls
```

## デフォルト構成

```
~/work-notes/
└── 2026-11-28-fix-login/
    ├── task.json      { title, status, next, records, body, todos, links }  ← CLI が書き、付箋アプリが読む
    ├── context.md     背景・決定事項・出典
    └── ...            成果物（PR 本文、図、レビュー用 HTML など）
```

`~/work-notes` 以外を使うときは `WORK_NOTES_DIR` を設定する。

## task.json

```json
{
  "title": "ログインの不具合を直す",
  "status": "active",
  "next": "PR 本文と図",
  "body": "セッション切れでログイン画面に戻らない。原因は Cookie の期限",
  "todos": [{ "text": "再現テストを書く", "done": true }, { "text": "修正", "done": false }],
  "links": ["owner/repo#12", "herdr:fix-login"],
  "records": [{ "at": "2026-11-28T09:00:00Z", "what": "review", "text": "指摘 2 件" }]
}
```

| 項目      | 中身                                                              | 書くコマンド                  |
| --------- | ----------------------------------------------------------------- | ----------------------------- |
| `title`   | 件名                                                              | `new`                         |
| `status`  | `active` / `done` / `dropped`                                     | `status`                      |
| `next`    | 次にやること（待っているなら何を待っているか）を 1 行              | `next`                        |
| `body`    | 何の件か・今どうなっているかを 2〜3 行（省略可）                  | `body`                        |
| `todos`   | やること。`{text, done}` の並び（省略可）                         | `todo` / `check`              |
| `links`   | PR・Issue（`owner/repo#12` か URL）、URL、`herdr:<名前>`（省略可） | `link`                        |
| `records` | 品質の実施記録。`{at, what, text}` の並び                         | `record`                      |

CLI は知らない項目をそのまま書き戻す。書き込みは一時ファイル（`task.json.tmp`）からの rename で、読む側が書きかけを掴まない。

## fusen との連携

`task.json` 1 つがカード 1 枚になる。fusen のボードにフォルダを置くと、カードに title・status・body・todos・next・記録のバッジ・links が出て、`task.json` が書き換わるたびに追従する（カードの高さも中身に合わせて変わる）。

```sh
fusen add --card "$(work-notes path fix-login)"              # カードとして置く（--in でグループの中へ）
fusen set <ノート> --link "$(work-notes path fix-login)"      # 既存のノートに要約 1 行を出すだけなら
```

アプリでは、フォルダ（または `task.json`）をボードにドロップするとカードになる。

- fusen は `task.json` を読むだけで書かない。知らない項目は無視する。カードのチェックリストもボードからは変えられない（`work-notes check` で変える）
- fusen は `task.json` そのものと、そのフォルダの両方を監視している。CLI の rename でも、エージェントが直接上書きしても反映される。書きかけで読めないときは前の表示のまま少し待って読み直す。監視できないときも 60 秒ごとに読み直す
- `fusen show` ではカードが `- card: <フォルダ> "件名"` と出て、その下に `> status · todos · next` の行が付く
- ノートにフォルダをリンクした場合は、status・next・記録のバッジだけが 1 行で出る
- fusen のフォルダ選択は `WORK_NOTES_DIR`（なければ `~/work-notes`）から始まる。Finder などから起動したアプリにはシェルの環境変数が届かないので、たいていは `~/work-notes` になる
- `task.json` の項目名や status の値を変えるときは fusen 側（`Sources/FusenCore/WorkNotes.swift`）も直す。項目を足すのは自由（fusen は無視し、CLI はそのまま書き戻す）
