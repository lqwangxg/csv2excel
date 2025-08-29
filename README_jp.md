[English](README.md) | [简体中文](README_cn.md)

# CSV から Excel への変換ツール

これは、CSV ファイルを Excel ファイルに変換するための Go プログラムです。コマンドラインフラグを使用した直接変換と、YAML 設定ファイルに基づいた変換の2つの操作モードをサポートしています。

## ソースからのビルド

以下のコマンドを実行することで、お使いのプラットフォーム用の実行可能ファイルをビルドできます。

```bash
go build
```

これにより、現在のディレクトリに `csv2excel`（Windows の場合は `csv2excel.exe`）実行可能ファイルが作成されます。

### クロスコンパイル

異なるプラットフォーム用にビルドするには、`GOOS` および `GOARCH` 環境変数を使用できます。

**Linux の場合：**
```bash
GOOS=linux GOARCH=amd64 go build -o csv2excel_linux
```

**Windows の場合：**
```bash
GOOS=windows GOARCH=amd64 go build -o csv2excel.exe
```

## 使用方法

ターミナルからプログラムを実行します。

```bash
./csv2excel <command> [flags]
```

### コマンド

*   `direct`：CSV ファイルを直接 Excel に変換します。
*   `config`：YAML 設定ファイルを使用して CSV を Excel に変換します。

---

## ダイレクトモード

`direct` コマンドを使用すると、1つまたは複数の CSV ファイルを Excel スプレッドシートにすばやく変換できます。

### 使用方法

```bash
./csv2excel direct [flags]
```

### フラグ

*   `-i, --input <path>`：入力 CSV ファイルのパス（複数回指定可能）。（必須）
*   `-o, --output <path>`：出力 Excel ファイルのパス。（デフォルトは "output.xlsx"）
*   `-t, --template <path>`：テンプレート Excel ファイルのパス。
*   `-d, --delimiter <char>`：CSV 区切り文字（例：`,` または `tab`）。（デフォルトは ","）

### 例

2つの CSV ファイル（`data1.csv` と `data2.csv`）を `report.xlsx` という名前の単一の Excel ファイルに変換するには：

```bash
./csv2excel direct -i data1.csv -i data2.csv -o report.xlsx
```

---

## 設定モード

`config` コマンドは、YAML 設定ファイルで定義されたルールに基づいて CSV ファイルを Excel スプレッドシートに処理します。このモードは、複数の CSV、異なる区切り文字、および特定のシート名を持つより複雑なシナリオに最適です。設定で指定されたシートがテンプレートに存在しない場合、出力 Excel ファイルに自動的に作成されます。

### 使用方法

```bash
./csv2excel config [flags]
```

### フラグ

*   `-f, --file <path>`：設定 YAML ファイルのパス。（必須）

### 設定ファイル（`config.yaml` の例）

`config.yaml` ファイルは、テンプレート Excel ファイル、出力 Excel ファイル、および CSV ファイルとそれらが入力される Excel シート間のマッピングを含む、全体的なプロセスを定義します。

```yaml
template: my_template.xlsx
output: final_report.xlsx
mappings:
  - csv_file: data1.csv
    delimiter: ","
    first_row_header: true
    sheet_name: SalesData
    headers:
      - "A": "Product ID"
      - "B": "Product Name"
      - "C": "Sales"
  - csv_file: data2.csv
    delimiter: "tab"
    first_row_header: false
    sheet_name: MarketingData
    headers:
      - "A": "Campaign"
      - "B": "Clicks"
      - "C": "Impressions"
```

**マッピングの詳細：**

*   `csv_file`：入力 CSV ファイルのパス。
*   `delimiter`：CSV ファイルで使用される区切り文字（例：カンマの場合は`,`、タブ区切り値の場合は`tab`または`tsv`）。指定しない場合、デフォルトはカンマです。
*   `first_row_header`：CSV ファイルの最初の行をヘッダーとして扱い、Excel シートに書き込む際にスキップするかどうかを示すブール値（`true` または `false`）。
*   `sheet_name`：CSV コンテンツがロードされる Excel ファイル内のシート名。シートが既に存在する場合、その内容は上書きされます。シートが存在しない場合、新しいシートが作成されます。
*   `headers`：オプションのマップのリスト。各マップは列の文字とそれに対応するヘッダーテキストを定義します（例：`- "A": "列 A の名前"`）。指定された場合、これらのヘッダーは Excel シートの最初の行に書き込まれ、CSV データは2行目から開始されます。

### 例

`config.yaml` に基づいて CSV ファイルを Excel レポートに変換するには：

```bash
./csv2excel config -f config.yaml
```