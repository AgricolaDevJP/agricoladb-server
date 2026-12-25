# masterdata

この CSV ファイルは Google Spreadsheet で生成しています。

https://docs.google.com/spreadsheets/d/1eqT968BcZLdOCiSCN9Pulcs7MhexrDiJ05H21xeHMNU/edit?usp=sharing

`is_official_ja` が 1 である日本語の情報は、日本語版製品のテキスト、もしくはエラッタ情報を引用しています。

`is_official_ja` が 0 である日本語の情報は、英語版・ドイツ語版製品のテキスト、もしくはエラッタ情報を翻訳したものです。

## インポート方法

### 準備

Google Cloudコンソールから、OAuth 2.0クライアント（デスクトップアプリ）を作成し、認証情報のjsonファイルをダウンロードする。これをcredentials.jsonとしてプロジェクトルートに配置する。

また、使用するプロジェクトでGoogle Spreadsheet APIを有効化しておく必要がある。

### インポート

```console
$ cd /path/to/agricoladb-server
$ go run ./cmd/masterdata-importer auth login
$ go run ./cmd/masterdata-importer import
```
