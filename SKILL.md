---
name: work-notes
description: 作業 1 件ごとに ~/work-notes へフォルダを作り、文脈・成果物・品質の実施記録・現状を `work-notes` CLI で残す。作業を始めるとき、段階が進んだとき、レビューやリファクタを済ませたとき、作業に戻ってきたとき、別のエージェントに引き継ぐときに使う。
---

# work-notes

エージェントの作業は速いが、人間はその速さで前提を追えない。work-notes は作業 1 件 = フォルダ 1 つに次のことを集め、人間とエージェントが同じ現状を見られるようにする。

1. **人間の理解を置き去りにしない**：人間が戻ってきたら、`next` と `context.md` で追いつける。人間が理解したかどうかは人間が記録する
2. **品質の実施記録を残す**：エージェントレビュー、リファクタ、テスト点検、実機確認を、やったときに根拠付きで記録する。記録の無いものはやっていないとみなす
3. **コンテキストをエージェント間で共有する**：引き継ぐときは会話ではなくフォルダを渡す。受け取った側は `context.md` から読む
4. **成果物をローカルに置く**：PR 本文、図、スクリーンショット、レビュー用 HTML、実験はこのフォルダに置く。外に出すのは人間が OK を出してから
5. **ダッシュボードに現状を同期する**：`task.json` 1 つがカード 1 枚になる。付箋アプリ fusen のボードに `fusen add --card "$(work-notes path <slug>)"` で置くと、title・status・body・todos・next・記録・links がカードに出て、CLI で書き換えるたびに追従する。段階が進んだら `next` を、やることが決まったら `todo` を、PR を出したら `link` を更新する

## CLI

`<slug>` はフォルダ名から日付を除いた部分（`2026-11-28-fix-login` なら `fix-login`）。`task.json` は手で書かず CLI で更新する。

| コマンド                                           | すること                                                                             |
| -------------------------------------------------- | ------------------------------------------------------------------------------------ |
| `work-notes new <slug> <title>`                    | 今日の日付でフォルダ、`task.json`、`context.md` を作り、パスを出す                   |
| `work-notes path <slug>`                           | フォルダのパスを出す。成果物の置き場所、引き継ぎ先に渡す場所                         |
| `work-notes next <slug> <text>`                    | 次にやること（待っているなら何を待っているか）を 1 行で書き換える                    |
| `work-notes record <slug> <what> <text>`           | 品質の実施記録を足す。`what` は `review` `simplify` `test` `check` `understood` など |
| `work-notes status <slug> <planned\|active\|done\|dropped>` | 状態を変える。`planned` は未着手で、着手したら `active` にする             |
| `work-notes body <slug> <text>`                    | カードの本文（何の件か・今どうなっているかを 2〜3 行）を書き換える                   |
| `work-notes todo <slug> <text>`                    | やることを 1 行足す。カードのチェックリストになる                                    |
| `work-notes check <slug> <n>`                      | n 番目（1 から）のやることを済みにする                                               |
| `work-notes link <slug> <target>`                  | 関連先を足す。PR・Issue（`owner/repo#12` か URL）、URL、`herdr:<ターミナル名>`        |
| `work-notes due <slug> <日付\|false> [--start <日付>]` | 期限（完了予定日）と着手予定日を付ける。`--start` を省くと今日。`false` で外す。日付は `2026-12-20` `12/20` `+7` `today` `明日` |
| `work-notes project <slug> <dir\|false>`           | 作業するリポジトリのフォルダを紐付ける。`false` で外す                               |
| `work-notes ls`                                    | 進行中（`active`）と未着手（`planned`）の件を、状態・期限付きで一覧する              |

`understood`（人間が自分の言葉で説明できる）は人間だけが記録する。エージェントは付けない。

## フォルダ

```
~/work-notes/YYYY-MM-DD-<slug>/     他人の PR のレビューは review-<repo>-pr<番号>
  ├ task.json    { title, status, next, records, body, todos, links, due, start, project }  ← CLI が書く。カード 1 枚
  ├ context.md   背景・要求・決定事項・出典。調査の結論
  └ ...          ほかはエージェントが判断して作る
```

- 同じ件の続きは既存フォルダを使う
- 成果物の名前は中身がわかる英語にし、版を増やさず上書きする（`-latest` `-2` を付けない）。例：`brief.md` `impl-report.md` `pr-body.md` `before.png` `review.html` `experiment/`

## 書き方

- 冒頭の 1 文で何の件かを示し、すぐ結論。判断材料はその後
- 「確かめたこと」と「確かめていないこと」を分けて書く
- 仕組み・データの流れは図にする
- 説明が長くなるなら、文章ではなく仕様を疑う
