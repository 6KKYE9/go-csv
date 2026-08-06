# go-csv

纯 Go 标准库写的 CSV 小工具。看行列统计、对数值列求和/均值、按列筛选，处理导出报表很顺手。

## 编译运行

先准备一个示例文件 `sample.csv`：

```csv
name,score,class
Alice,90,A
Bob,75,B
Cara,88,A
```

然后：

```powershell
go run . stats sample.csv
go run . sum sample.csv -col score
go run . mean sample.csv -col score
go run . filter sample.csv -col class -val A
```

`-col` 可以填列名（如 `score`），也可以填 1 起的列号（如 `2`）。

## 子命令

| 命令 | 说明 |
|------|------|
| `stats <文件>` | 行数、列数、每列是数值/文本/混合 |
| `sum <文件> -col <列>` | 数值列求和 |
| `mean <文件> -col <列>` | 数值列求均值 |
| `filter <文件> -col <列> -val <值>` | 按某列等于某值筛选行 |

## 设计要点

- 解析用 `encoding/csv`，并把 `FieldsPerRecord` 设为 -1，容忍某些行少几列的导出文件。
- 列索引同时支持「列名」和「列号」，内部统一转成下标。
- 非数值单元格在 sum/mean 时会被自动跳过，不会让整列算崩。

适合临时处理 Excel 导出的 csv，不必为此开个 Python 环境。
