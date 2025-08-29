[English](README.md) | [日本語](README_jp.md)

# CSV 到 Excel 转换器

这是一个 Go 程序，用于将 CSV 文件转换为 Excel 文件。它支持两种操作模式：使用命令行标志直接转换，以及基于 YAML 配置文件进行转换。

## 从源代码构建

您可以通过运行以下命令为您的平台构建可执行文件：

```bash
go build
```

这将在当前目录中创建一个 `csv2excel`（在 Windows 上为 `csv2excel.exe`）可执行文件。

### 交叉编译

要为不同的平台构建，您可以使用 `GOOS` 和 `GOARCH` 环境变量。

**对于 Linux：**
```bash
GOOS=linux GOARCH=amd64 go build -o csv2excel_linux
```

**对于 Windows：**
```bash
GOOS=windows GOARCH=amd64 go build -o csv2excel.exe
```

## 用法

从您的终端运行程序：

```bash
./csv2excel <command> [flags]
```

### 命令

*   `direct`：直接将 CSV 文件转换为 Excel。
*   `config`：使用 YAML 配置文件将 CSV 转换为 Excel。

---

## 直接模式

`direct` 命令允许您快速将一个或多个 CSV 文件转换为 Excel 电子表格。

### 用法

```bash
./csv2excel direct [flags]
```

### 标志

*   `-i, --input <path>`：输入 CSV 文件的路径（可以指定多次）。（必需）
*   `-o, --output <path>`：输出 Excel 文件的路径。（默认为 "output.xlsx"）
*   `-t, --template <path>`：模板 Excel 文件的路径。
*   `-d, --delimiter <char>`：CSV 分隔符（例如，`,` 或 `tab`）。（默认为 ","）

### 示例

要将两个 CSV 文件（`data1.csv` 和 `data2.csv`）转换为名为 `report.xlsx` 的单个 Excel 文件：

```bash
./csv2excel direct -i data1.csv -i data2.csv -o report.xlsx
```

---

## 配置模式

`config` 命令根据 YAML 配置文件中定义的规则将 CSV 文件处理到 Excel 电子表格中。此模式非常适合具有多个 CSV、不同分隔符和特定工作表名称的更复杂场景。如果配置中指定的工作表在模板中不存在，它将自动在输出 Excel 文件中创建。

### 用法

```bash
./csv2excel config [flags]
```

### 标志

*   `-f, --file <path>`：配置 YAML 文件的路径。（必需）

### 配置文件（`config.yaml` 示例）

`config.yaml` 文件定义了整个过程，包括模板 Excel 文件、输出 Excel 文件以及 CSV 文件与其应填充的 Excel 工作表之间的映射。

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

**映射详情：**

*   `csv_file`：输入 CSV 文件的路径。
*   `delimiter`：CSV 文件中使用的分隔符（例如，`,` 用于逗号，`tab` 或 `tsv` 用于制表符分隔值）。如果未指定，则默认为逗号。
*   `first_row_header`：一个布尔值（`true` 或 `false`），指示 CSV 文件的第一行是否应被视为标题并在写入 Excel 工作表时跳过。
*   `sheet_name`：Excel 文件中将加载 CSV 内容的工作表名称。如果工作表已存在，其内容将被覆盖。如果工作表不存在，将创建一个新的。
*   `headers`：一个可选的映射列表，其中每个映射定义一个列字母及其对应的标题文本（例如，`- "A": "列 A 名称"`）。如果提供，这些标题将写入 Excel 工作表的第一行，并且 CSV 数据将从第二行开始。

### 示例

要根据 `config.yaml` 将 CSV 文件转换为 Excel 报告：

```bash
./csv2excel config -f config.yaml
```