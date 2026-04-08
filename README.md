# torpconverter-go

電動デバイス用スクリプトをフォーマット間で変換する Go 製 CLI ツール及びライブラリ。

[TorpCsv](https://github.com/torpcsv) 氏の [TorpConverter](https://ci-en.dlsite.com/creator/17538/article/1772365) のアルゴリズムを使用しています。

## Capability

| 変換元            | 変換先            |
| ----------------- | ----------------- |
| Fleshlight Launch | A10 ピストン SA   |
| Fleshlight Launch | A10 サイクロン SA |
| A10 ピストン SA   | Fleshlight Launch |
| A10 サイクロン SA | Fleshlight Launch |
| A10 ピストン SA   | A10 サイクロン SA |
| A10 サイクロン SA | A10 ピストン SA   |

## Usage

```bash
torpconverter --from <type> --to <type> <入力ファイル> [--output <出力ファイル>]
```

`<type>` に指定できる値: `fll` / `a10piston` / `a10cyclone`

| フラグ     | 必須 | 説明                                                            |
| ---------- | ---- | --------------------------------------------------------------- |
| `--from`   | ✅   | 変換元フォーマット                                              |
| `--to`     | ✅   | 変換先フォーマット                                              |
| `--output` | —    | 出力ファイルパス（省略時: `<元ファイル名>_converted.<拡張子>`） |

**例:**

```bash
# Fleshlight Launch → A10 ピストン SA
torpconverter --from fll --to a10piston script.funscript

# A10 サイクロン SA → Fleshlight Launch（出力先を明示）
torpconverter --from a10cyclone --to fll script.csv --output output.funscript
```

## Licence

MIT — Copyright (c) 2018 [TorpCsv](https://github.com/torpcsv)

オリジナル: [TorpConverter](https://ci-en.dlsite.com/creator/17538/article/1772365)
