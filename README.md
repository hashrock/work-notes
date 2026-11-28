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
work-notes ls
```

## デフォルト構成

```
~/work-notes/
└── 2026-11-28-fix-login/
    ├── task.json      { title, status, next, records }  ← CLI が書き、付箋アプリが読む
    ├── context.md     背景・決定事項・出典
    └── ...            成果物（PR 本文、図、レビュー用 HTML など）
```

`~/work-notes` 以外を使うときは `WORK_NOTES_DIR` を設定する。

## fusen との連携

付箋アプリ fusen のノートに作業フォルダをリンクすると、そのノートに `task.json` の要約が 1 行で出る。リンクしたときにノートは 1 行ぶん伸び、外すと縮む（`task.json` のあるフォルダのときだけ）。

```sh
fusen set <ノート> --link "$(work-notes path fix-login)"
```

| task.json の項目 | ノートでの見え方                                                                                |
| ---------------- | ----------------------------------------------------------------------------------------------- |
| `status`         | バッジ（active / done / dropped）。done と dropped は要約とリンクのチップを薄く出す             |
| `next`           | status の右。幅が足りなければここを省略する（ホバーで全文）                                      |
| `records[].what` | 種類ごとのバッジ。2 件以上なら `×件数`、ホバーで最新の `text`。`understood` だけ目立つ色にする |
| `title`          | リンクのチップのツールチップ                                                                     |

- fusen は `task.json` を読むだけで書かない。知らない項目は無視する
- fusen はリンク先のフォルダを監視していて、CLI が書き換えるとすぐ反映される。CLI が一時ファイル（`task.json.tmp`）から rename して書くのは、fusen が読みかけを掴まないため。監視できないときも 60 秒ごとに読み直す
- `task.json` の無いフォルダは、ただのフォルダリンクとして出る
- 要約が出るのはノートとデスクトップの付箋。グループの見出しには出さず、チップを薄くするのとツールチップだけ
- fusen のフォルダ選択は `WORK_NOTES_DIR`（なければ `~/work-notes`）から始まる。Finder などから起動したアプリにはシェルの環境変数が届かないので、たいていは `~/work-notes` になる
- `task.json` の項目名や status の値を変えるときは fusen 側（`Sources/FusenCore/WorkNotes.swift`）も直す。項目を足すのは自由（fusen は無視し、CLI はそのまま書き戻す）
